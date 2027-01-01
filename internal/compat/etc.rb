# Keep the compiled extension's sysconf and processor count.
# WASI has a single guest identity and no host account database.
require "etc.so"

module Etc
  # Keep the WASI struct's positional fields first. The guest has no
  # password login, password aging or per-user disk quotas.
  fields = Passwd.members | %i[passwd gecos age comment quota]
  if fields != Passwd.members
    remove_const(:Passwd)
    Passwd = Struct.new(*fields)
  end
  Group = Struct.new(:name, :passwd, :gid, :mem) unless const_defined?(:Group, false)

  module GuestAccounts
    def getpwuid(uid = Process.uid)
      id = Integer.try_convert(uid) or raise TypeError, "expected uid"
      raise ArgumentError, "can't find user for #{id}" unless id == Process.uid
      name = id.zero? ? "root" : "guest"
      entry = Passwd.new
      entry.name, entry.uid, entry.gid = name, id, Process.gid
      entry.dir, entry.shell = ENV.fetch("HOME", "/tmp"), ""
      entry.passwd, entry.age, entry.quota = "*", 0, 0
      entry.gecos, entry.comment = name.dup, "WASI #{name}"
      entry
    end

    def getgrgid(gid = Process.gid)
      id = Integer.try_convert(gid) or raise TypeError, "expected gid"
      raise ArgumentError, "can't find group for #{id}" unless id == Process.gid
      name = id.zero? ? "root" : "guest"
      Group.new(name, "x", id, [name])
    end

    def getpwnam(name)
      name = String.try_convert(name) or raise TypeError, "expected username"
      account = getpwuid
      raise ArgumentError, "can't find user for #{name}" unless name == account.name
      account
    end

    def getgrnam(name)
      name = String.try_convert(name) or raise TypeError, "expected group name"
      group = getgrgid
      raise ArgumentError, "can't find group for #{name}" unless name == group.name
      group
    end

    def setpwent = (@passwd_read = false; nil)
    def setgrent = (@group_read = false; nil)
    def endpwent = setpwent
    def endgrent = setgrent
    def getpwent
      return if @passwd_read
      @passwd_read = true
      getpwuid
    end
    def getgrent
      return if @group_read
      @group_read = true
      getgrgid
    end

    def passwd
      return getpwent unless block_given?
      yield getpwuid
      nil
    end
    def group
      return getgrent unless block_given?
      yield getgrgid
      nil
    end

    def uname
      {sysname: "WASI", nodename: "localhost", release: "preview1",
       version: RUBY_PLATFORM, machine: RUBY_PLATFORM.split("-").first}
    end

    def confstr(key)
      id = Integer.try_convert(key) or raise TypeError, "expected confstr name"
      return "/usr/local/bin:/usr/local/lib/ruby/libexec" if id == CS_PATH
      raise ArgumentError, "invalid confstr name" unless constants.grep(/^CS_/).any? { |key| const_get(key) == id }
      nil
    end
  end
  singleton_class.prepend(GuestAccounts)

  module GuestEntries
    def each(&block)
      return enum_for(:each) unless block
      if equal?(Etc::Passwd)
        Etc.passwd(&block)
      else
        Etc.group(&block)
      end
      self
    end
  end
  Passwd.singleton_class.prepend(GuestEntries)
  Group.singleton_class.prepend(GuestEntries)
end
