require "gruby_bootsnap"

module Bootsnap::LoadPathCache::Native
  def self.scan_dir(path)
    files, dirs = [], []
    begin
      children = Dir.children(path)
    rescue Errno::ENOENT, Errno::ENOTDIR
      return [files, dirs]
    end
    children.each_slice(32) do |slice|
      entries = slice.filter_map do |name|
        next if name.start_with?(".")
        full = File.join(path, name)
        directory = File.directory?(full)
        [name, directory] if directory || File.file?(full)
      end
      names, subdirs = __native_scan(entries)
      files.concat(names)
      dirs.concat(subdirs)
    end
    [files, dirs]
  end
end
