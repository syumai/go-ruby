module FFI
  # Marshal preserves type identity for builtins in reconstituted call
  # signatures. Their sizes and alignments come from the receiving ABI.
  class Type::Builtin
    def _dump(_level) = name.to_s
    def self._load(name)
      type = Type.const_get(name.upcase, false)
      raise TypeError unless Type::Builtin === type
      type
    end
  end

  # One-shot guest Ractors run in a separate VM. Import only the frozen
  # declaration tables referred to by the block, without evaluating the
  # parent file or copying open handles or the parent's callback registry.
  module RactorBindings
    class AnonymousRecord < Struct; end

    def self.setup(source, block, iseq, args)
      definitions = {}
      entries = export(block, iseq, definitions)
      payload = arguments(args, definitions)
      unless definitions.empty?
        source << "FFI::RactorBindings.prepare(Marshal.load(#{Marshal.dump(definitions).dump}.b))\n"
      end
      unless entries.empty?
        source << "FFI::RactorBindings.import(Marshal.load(#{Marshal.dump(entries).dump}.b))\n"
      end
      payload
    end

    def self.arguments(args, definitions)
      args.map do |arg|
        if Struct === arg && !arg.class.name && Ractor.shareable?(arg) &&
            arg.layout.fields.all? { |f| FORMATS.key?(f.type.name) }
          # Anonymous classes cannot be marshalled by name. Preserve the
          # immutable scalar layout and a private copy of its storage.
          record = AnonymousRecord.allocate
          record.instance_variable_set(:@layout, arg.layout)
          record.instance_variable_set(:@pointer, arg.pointer.dup)
          next record
        end
        if Function === arg && Ractor.shareable?(arg)
          target = arg.send(:callable)
          if Module === target && target.name && target.respond_to?(:call)
            code = RubyVM::InstructionSequence.of(target.method(:call))
            if code&.script_lines
              src = GuestProcess.retained_source(code)
              definitions[target.name] = [:callback, src] if /\Adef\s+self\.call\b/.match?(src)
            end
          end
        end
        arg
      end
    end

    def self.export(block, iseq, definitions)
      nesting = block.binding.eval("::Module.nesting") + [Object]
      entries = {}
      iseq.to_a.last.each do |insn|
        next unless Array === insn && insn.first == :opt_getconstant_path
        path = insn[1]
        absolute = path.first == :""
        path = path.drop(1) if absolute
        key = path.first
        next unless Symbol === key && key != :FFI
        scopes = absolute ? [Object] : nesting
        owner = scopes.find { |mod| mod.const_defined?(key, false) && !mod.autoload?(key) }
        next unless owner
        mod = owner.const_get(key, false)
        next unless Module === mod
        if Library === mod && mod.frozen? && mod.name
          functions = mod.attached_functions
          next unless functions.values.all? { |f| Function === f || VariadicInvoker === f }
          structs = mod.constants(false).filter_map do |name|
            next if mod.autoload?(name)
            klass = mod.const_get(name, false)
            [name, klass.layout] if Class === klass && klass < Struct
          end.to_h
          definitions[mod.name] = [:library, structs.keys]
          entries[key] = [:library, mod.name, structs, functions, mod.instance_variable_get(:@ffi_enums),
                          mod.instance_variable_get(:@ffi_typedefs)]
        elsif Class === mod && mod < Struct && mod.layout&.frozen?
          entries[key] = [:struct, mod.layout]
        elsif path.size == 2 && mod.const_defined?(path.last, false) && !mod.autoload?(path.last)
          value = mod.const_get(path.last, false)
          next unless String === value && value.frozen? && DynamicLibrary.registered?(value)
          entries[key] ||= [:paths, {}]
          entries[key][1][path.last] = value
        end
      end
      entries
    end

    def self.restore_layout(klass, layout)
      klass.instance_variable_set(:@layout, Ractor.make_shareable(layout))
      klass
    end

    # Marshal resolves class references before loading converter objects.
    # Define their namespaces first, never modifying a preloaded module.
    def self.prepare(definitions)
      created = {}
      definitions.each do |path, (kind, data)|
        mod = path.split("::").reduce(Object) do |parent, name|
          if parent.const_defined?(name, false)
            existing = parent.const_get(name, false)
            raise Ractor::IsolationError, "namespace conflict" unless created[existing]
            existing
          else
            child = parent.const_set(name, Module.new)
            created[child] = true
            child
          end
        end
        if kind == :library
          data.each { |key| mod.const_set(key, Class.new(Struct)) }
        else
          mod.module_eval(data)
          mod.freeze
        end
      end
    end

    def self.import(entries)
      entries.each do |key, (kind, data, structs, functions, enums, types)|
        next if kind != :library && Object.const_defined?(key, false)
        if kind == :struct
          Object.const_set(key, restore_layout(Class.new(Struct), data))
          next
        end
        if kind == :paths
          mod = Object.const_set(key, Module.new)
          data.each { |name, path| mod.const_set(name, path.freeze) }
        else
          mod = Object.const_get(data, false)
          Object.const_set(key, mod) unless Object.const_defined?(key, false)
          mod.extend(Library)
          structs.each do |name, layout|
            restore_layout(mod.const_get(name, false), layout)
          end
          mod.instance_variable_set(:@ffi_enums, enums) if enums
          mod.instance_variable_set(:@ffi_typedefs, types) if types
          functions.each { |name, function| function.attach(mod, name) }
        end
        mod.freeze
      end
    end
  end
end
