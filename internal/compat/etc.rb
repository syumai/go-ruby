# Keep the compiled extension's sysconf, processor count and passwd struct.
# WASI has a single guest identity and no host account database.
require "etc.so"

module Etc
  Group = Struct.new(:name, :passwd, :gid, :mem) unless const_defined?(:Group, false)

  def self.getpwuid(uid = Process.uid)
    id = Integer.try_convert(uid) or raise TypeError, "expected uid"
    raise ArgumentError, "can't find user for #{id}" unless id == Process.uid
    Passwd.new("root", id, Process.gid, ENV.fetch("HOME", "/tmp"), "")
  end

  def self.getgrgid(gid = Process.gid)
    id = Integer.try_convert(gid) or raise TypeError, "expected gid"
    raise ArgumentError, "can't find group for #{id}" unless id == Process.gid
    Group.new("root", "x", id, ["root"])
  end

  def self.getpwnam(name)
    name = String.try_convert(name) or raise TypeError, "expected username"
    account = getpwuid
    raise ArgumentError, "can't find user for #{name}" unless name == account.name
    account
  end

  def self.getgrnam(name)
    name = String.try_convert(name) or raise TypeError, "expected group name"
    group = getgrgid
    raise ArgumentError, "can't find group for #{name}" unless name == group.name
    group
  end

  def self.setpwent = (@passwd_read = false; nil)
  def self.setgrent = (@group_read = false; nil)
  def self.endpwent = setpwent
  def self.endgrent = setgrent
  def self.getpwent
    return if @passwd_read
    @passwd_read = true
    getpwuid
  end
  def self.getgrent
    return if @group_read
    @group_read = true
    getgrgid
  end

  def self.passwd
    return getpwent unless block_given?
    yield getpwuid
    nil
  end
  def self.group
    return getgrent unless block_given?
    yield getgrgid
    nil
  end

  def Passwd.each(&block)
    return enum_for(:each) unless block
    Etc.passwd(&block)
    self
  end
  def Group.each(&block)
    return enum_for(:each) unless block
    Etc.group(&block)
    self
  end

  def self.uname
    {sysname: "WASI", nodename: "localhost", release: "preview1",
     version: RUBY_PLATFORM, machine: RUBY_PLATFORM.split("-").first}
  end

  def self.confstr(key)
    id = Integer.try_convert(key) or raise TypeError, "expected confstr name"
    return "/usr/local/bin:/usr/local/lib/ruby/libexec" if id == CS_PATH
    raise ArgumentError, "invalid confstr name" unless constants.grep(/^CS_/).any? { |key| const_get(key) == id }
    nil
  end
end
