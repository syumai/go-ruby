package ruby

import (
	"context"
	"testing"
	"time"
)

func TestGuestProcesses(t *testing.T) {
	for _, test := range []struct{ script, want string }{
		{`require "tmpdir"
 require "open3"
 Dir.mktmpdir do |dir|
   File.write("#{dir}/lib.rb", "raise if defined?(DATA)\n__END__\nignored")
   File.write("#{dir}/normal.rb", "require_relative 'lib'\ns = <<TEXT\n__END__\nTEXT\np defined?(DATA)")
   File.binwrite("#{dir}/data.rb", "p DATA.class, DATA.read.bytes\r\n__END__\r\nabc\x00\xff".b)
   %w[normal.rb data.rb].each do |script|
     out, err, status = Open3.capture3("ruby", script, chdir: dir)
     raise err unless status.success?
     print out
   end
 end`, "nil\nFile\n[97, 98, 99, 0, 255]\n"},
		{`pid = Process.spawn("ruby", "-e", "exit 3")
 p Process.wait(pid) == pid, $?.exitstatus
 parent = $?
 Thread.new {
   raise if Process.last_status
   Process.wait(Process.spawn("ruby", "-e", "exit 5"))
   Thread.pass
   raise unless $?.exitstatus == 5
 }.join
 p $?.equal?(parent)
 pid = Process.spawn("ruby", "-e", "exit 7")
 result = Process::Status.wait(pid)
 p result.exitstatus, $?.equal?(parent)
 pid = Process.spawn("ruby", "-e", "raise :unreachable")
 p Process.wait2(pid, Process::WNOHANG)
 Process.kill(:KILL, pid)
 _, status = Process.wait2(pid)
 p status.signaled?, status.termsig, status.success?, $?.equal?(status)
 Thread.pass
 begin; Process.wait(pid); rescue Errno::ECHILD; p :reaped; end`, "true\n3\ntrue\n7\ntrue\nnil\ntrue\n9\nnil\ntrue\n:reaped\n"},
		{`pid = Process.spawn("ruby", "-e", "exit 4")
 flags = Class.new(BasicObject) { def to_int = ::Process::WNOHANG }.new
 p Process.waitpid(pid, flags)
 Thread.pass
 p Process.waitpid2(pid, Process::WNOHANG).last.exitstatus
 IO.pipe do |reader,writer|
  pid = Process.spawn("ruby", "-e", "exit(STDIN.read.size)", in: reader)
  reader.close
  p Process::Status.wait(pid, Process::WNOHANG)
  writer.write("tea")
  writer.close
  p Process::Status.wait(pid, Process::WNOHANG).exitstatus
 end`, "nil\n4\nnil\n3\n"},
		{`p Process::CLOCK_MONOTONIC, Process::CLOCK_REALTIME
 p Process.clock_gettime(1, :nanosecond).is_a?(Integer), Process.clock_getres(0).positive?
 p Process.clock_gettime(:CLOCK_MONOTONIC).is_a?(Float)`, "1\n0\ntrue\ntrue\ntrue\n"},
		{`require "open3"
 ["-", "--"].each do |separator|
   args = separator == "-" ? ["-"] : ["--", "-"]
   out, err, status = Open3.capture3("ruby", "-rjson", *args, "49152", "-w", stdin_data: 'puts $0, ARGV, JSON.generate([1])')
   raise err unless status.success?
   print out
 end`, "-\n49152\n-w\n[1]\n-\n49152\n-w\n[1]\n"},
		{`out = %x(/usr/local/bin/ruby -Ilib -e 'print "tea"; exit 7')
 p out, $?.exitstatus, out.encoding == Encoding.default_external
 p Kernel.send(:"\x60", "ruby -e 'print 123'")
 p IO.popen("ruby -e 'print 1; print 2'", &:read)
 ["ruby -v; echo bad", "ruby -v | cat", "ruby -v > file", "ruby -e $(echo bad)", "ruby -e 'broken", "/bin/sh"].each do |command|
   begin
     Kernel.send(:"\x60", command)
     raise "unsupported command accepted"
   rescue Errno::ENOENT
   end
 end`, "\"tea\"\n7\ntrue\n\"123\"\n\"12\"\n"},
		{`require "tmpdir"
 require "open3"
 Dir.mktmpdir do |dir|
   File.write("#{dir}/hello.rb", "puts 123")
   p Open3.capture3({"RUBYLIB" => dir}, "ruby", "-rhello", "-e", "nil", chdir: dir).first
   File.write("#{dir}/probe.rb", "puts File.read('message')")
   File.write("#{dir}/message", "from guest")
   p Open3.capture3("ruby", "probe.rb", chdir: dir).first
   p IO.popen("ruby probe.rb", chdir: dir, &:read)
   p IO.popen({"FOO"=>"guest"}, ["ruby", "-e", "print ENV['FOO']"], &:read)
   p IO.popen("ruby -v", &:read).strip == RUBY_DESCRIPTION
 end`, "\"123\\n\"\n\"from guest\\n\"\n\"from guest\\n\"\n\"guest\"\ntrue\n"},
		{`require "tmpdir"
 require "open3"
 Dir.mktmpdir do |dir|
   Dir.mkdir("#{dir}/bin")
   File.write("#{dir}/bin/probe", "puts File.basename($0), ARGV")
   out, err, status = Open3.capture3({"PATH"=>"bin"}, "ruby", "-S", "probe", "--guest", chdir: dir)
   p out, err, status.success?
   out, err, status = Open3.capture3({"PATH"=>"bin"}, "ruby", "-S", "missing", chdir: dir)
   p out.empty?, !err.empty?, status.success?
 end
 out, err, status = Open3.capture3("ruby", "-S", "bundle", "--version")
 require "bundler"
 p out.strip == Bundler::VERSION, err, status.success?
 p Open3.capture3("exit").last.exitstatus, Open3.capture3("exit 42").last.exitstatus`, "\"probe\\n--guest\\n\"\n\"\"\ntrue\ntrue\ntrue\nfalse\ntrue\n\"\"\ntrue\n0\n42\n"},
		{`class Worker < Thread
   def initialize(n, &block) = super(n + 1, &block)
 end
 t = Worker.new(41) { |n| [Thread.current.class, n] }
 p t.join.equal?(t), t.value
 s = Class.new(Thread)
 [:new, :start, :fork].each do |method|
   t = s.public_send(method) { raise "stopped task ran" }
   raise unless t.class == s && Thread.kill(t).equal?(t) && !t.alive?
 end`, "true\n[Worker, 42]\n"},
		{`id = Thread.current.native_thread_id
 raise id.inspect unless Integer === id && id.positive?
 child = Thread.new { Thread.pass; Thread.current.native_thread_id }
 raise unless child.native_thread_id == id
 Thread.pass
 raise unless child.native_thread_id == id && child.value == id
 raise unless child.native_thread_id.nil?
 stopped = Thread.new { raise "unexpected execution" }
 stopped.kill
 raise unless stopped.native_thread_id.nil?
 p Thread.main.native_thread_id == id`, "true\n"},
		{`parent = Thread.current
 parent[:key] = :main
 child = Thread.new do
   Thread.current.name = "worker"
   Thread.current[:key] = :child
   Thread.pass
   [Thread.current, Thread.current[:key]]
 end
 p child.is_a?(Thread), Thread.list.include?(child)
 worker, key = child.value
 p worker.equal?(child), worker.name, key, parent[:key], Thread.list.include?(child)
`, "true\ntrue\ntrue\n\"worker\"\n:child\n:main\nfalse\n"},
		{`queue = Queue.new
 failed = Thread.new { raise "worker failed" }
 producer = Thread.new { queue << :ok }
 p queue.pop
 producer.join
 begin; failed.value; rescue RuntimeError => e; puts e.message; end
`, ":ok\nworker failed\n"},
		{`events = []
 worker = Thread.new { events << 1; sleep 0; events << 3 }
 Kernel.sleep(0)
 events << 2
 worker.join
 p events
`, "[1, 2, 3]\n"},
		{`requests, replies = Queue.new, Queue.new
 worker = Thread.new do
   replies << :ready
   replies << requests.shift.reverse
   requests.deq
 end
 p replies.pop, worker.alive?
 requests << "abc"
 p replies.deq
 requests.close
 p worker.value
 begin; replies.pop(true); rescue ThreadError; p :empty; end
 mutex = Mutex.new.lock
 blocked = Thread.new { replies << :waiting; mutex.lock; mutex.unlock; :done }
 p replies.pop, blocked.alive?
 mutex.unlock
 p blocked.value
`, ":ready\ntrue\n\"cba\"\nnil\n:empty\n:waiting\ntrue\n:done\n"},
		{`m = Mutex.new
 cv = ConditionVariable.new
 ready = false
 a = Thread.new { m.synchronize { cv.wait(m) until ready; m.owned? } }
 b = Thread.new { m.synchronize { ready = true; cv.signal } }
 p a.join(0), a.value, b.alive?
 m.synchronize { cv.wait(m, 0); p m.owned? }
`, "nil\ntrue\nfalse\ntrue\n"},
		{`args = ["ruby", "-e", "puts :out; warn :err"]
 opts = {1 => "/tmp/stdout", 2 => IO::NULL}.freeze
 p system(*args, opts), File.read("/tmp/stdout")
 pid = spawn(*args, [2, 1] => "/tmp/both")
 Process.wait(pid)
 p File.read("/tmp/both")
 begin
   system(*args, 2 => IO::NULL, err: IO::NULL)
   raise "duplicate accepted"
 rescue ArgumentError
 end`, "true\n\"out\\n\"\n\"out\\nerr\\n\"\n"},
		{`p system("rdoc -q; echo hello"), system("rdoc", "--version")
 puts "guest"`, "nil\nnil\nguest\n"},
		{`require "tmpdir"
 Dir.mktmpdir do |root|
   Dir.chdir(root) do
     Dir.mkdir("real")
     File.write("real/test.rb", "puts 42")
     File.symlink("real", "link")
     File.write("check.rb", 'require "link/test"; require "real/test"')
     p system("ruby", "-I.", "check.rb", out: "out", err: "out")
     p File.read("out")
     p system("sh", "-c", "exit 0")
   end
 end`, "true\n\"42\\n\"\nnil\n"},
		{`require "open3"
 p system(":", exception: true)
 out, status = Open3.capture2({"LABEL"=>"safe value"}, 'echo $LABEL')
 p out, status.success?
 Open3.popen3('echo "two words"') do |i,o,e,w|
   i.close
   p w.class, w.value.pid == w.pid, o.read
 end
 p system("echo x; exit 1"), system("echo $(id)")`, "true\n\"safe value\\n\"\ntrue\nProcess::Waiter\ntrue\n\"two words\\n\"\nnil\nnil\n"},
		{`require "open3"
 out, status = Open3.capture2e("ruby", "-e", "puts Dir.pwd; warn 'hello'", chdir: "/tmp")
 p out, status.success?`, "\"/tmp\\nhello\\n\"\ntrue\n"},
		{`p IO.popen(["ruby","-e", "puts 42"], &:read)`, "\"42\\n\"\n"},
		{`pid = spawn("ruby", "-e", "puts 42; warn :done; exit 17", [:out, :err] => "/tmp/spawn.log")
 p Process.wait(pid) == pid, $?.class, $?.pid == pid, $?.exitstatus, File.read("/tmp/spawn.log")
 begin; Process.wait(pid); rescue Errno::ECHILD; p :reaped; end
 other = spawn("ruby", "-e", "exit 0")
 child, status = Process.waitpid2
 p child == other, $?.equal?(status), status.success?
 p system("ruby", "-e", "exit 5"), $?.exitstatus`, "true\nProcess::Status\ntrue\n17\n\"42\\ndone\\n\"\n:reaped\ntrue\ntrue\ntrue\nfalse\n5\n"},
		{`IO.pipe do |r, w|
  t = Thread.start { w.write("hello"); w.close }
  p r.read_nonblock(1, exception: false), r.read(0), r.read, r.read
  t.join
end
IO.pipe do |r, w|
  t = Thread.start { r.read }
  Thread.pass
  w.write("world")
  w.close
  p t.value
end`, ":wait_readable\n\"\"\n\"hello\"\n\"\"\n\"world\"\n"},
		{`i,w = IO.pipe; r,o=IO.pipe
 pid=spawn("ruby",in:i,out:o)
 i.close; o.close
 reader=Thread.new{r.read}
 w.write("puts 12; exit 3"); w.close
 p reader.value, Process.wait2(pid).last.exitstatus`, "\"12\\n\"\n3\n"},
		{`File.write("/ractor_file.rb", "def run_loaded; Ractor.new(6) { |n| n * 7 }.value; end")
 require "/ractor_file"
 File.write("/ractor_file.rb", "raise 'reloaded'")
 p run_loaded`, "42\n"},
		{`class Accumulator
   raise "replayed class body" unless Ractor.main?
   def initialize = @sum = 0
   def add(n) = @sum += n
 end
 p Ractor.new { Accumulator.new.add(7) }.value`, "7\n"},
		{`Ractor.current.send(42)
 p Ractor.receive(timeout: 1), Ractor.recv(timeout: 0), Ractor.receive(timeout: 0.01)`, "42\nnil\nnil\n"},
		{`a = Ractor.new { Ractor.main.send(:first); Ractor.main << nil; 7 }
 b = Ractor.new { Ractor.main.send(:second); 8 }
 p Ractor.receive, Ractor.receive, Ractor.receive, a.value, b.value`, ":first\n:second\nnil\n7\n8\n"},
		{`2.times { Ractor.new { Ractor.main.send(:started); sleep } }
 2.times { p Ractor.receive }`, ":started\n:started\n"},
		{`r = Ractor.new(name: "parent") { [Ractor.receive, Ractor.receive] }
 raise unless Ractor === r && Ractor.shareable?(r) && r.inspect.include?("running")
 message = ["before"]
 raise unless r.send(message).equal?(r)
 message << "after"
 r.default_port.send(nil)
 GC.start
 raise unless r.join.equal?(r) && r.default_port.closed? && r.inspect.include?("terminated")
 p r.value
 begin
   r.send(1)
 rescue Ractor::ClosedError
   puts :closed
 end`, "[[\"before\"], nil]\nclosed\n"},
		{`a = Ractor.new { 7 }
 b = Ractor.new { 8 }
 selected, value = Ractor.select(a,b)
 raise unless Ractor === selected && selected.equal?(a)
 p value, b.value`, "7\n8\n"},
		{`r = Ractor.new(name: "box") { Ractor.receive + 1 }
 r.send(41)
 p r.name, r.value, r.alive?`, "\"box\"\n42\nfalse\n"},
		{`r = Ractor.new { raise ArgumentError, "bad" unless Ractor.main? }
		begin
		  r.value
		rescue Ractor::RemoteError => e
		  p e.ractor.equal?(r), e.cause.class, e.cause.message, Ractor.main?
		end`, "true\nArgumentError\n\"bad\"\ntrue\n"},
		{`port = Ractor::Port.new
 r = Ractor.new { 42 }
 p r.monitor(port), r.unmonitor(port).equal?(r)
 r.monitor(port)
 r.join
 GC.start
 p r.monitor(port)
 port.send(:done)
 2.times { actor, status = port.receive; p actor.equal?(r), status }
 p port.receive, r.value`, "true\ntrue\nfalse\ntrue\n:exited\ntrue\n:exited\n:done\n42\n"},
		{`r = Ractor.new { sleep }; p r.alive?`, "true\n"},
		{`a="foo".freeze; b,c=Ractor.new(a){|s| [s,s.reverse]}.value; p a.equal?(b),c`, "true\n\"oof\"\n"},
		{`begin; IO.popen(["sh","-c","exit"]);rescue Errno::ENOENT;puts "denied";end`, "denied\n"},
	} {
		r, err := Run(context.Background(), test.script, Config{GuestProcesses: true})
		if err != nil || r.Status != 0 || r.Stdout != test.want || r.Stderr != "" {
			t.Errorf("%s: %+v %v", test.script, r, err)
		}
	}
}

func TestGuestProcessIsolation(t *testing.T) {
	r, err := Run(context.Background(), `
 File.write("/private", "parent")
 p IO.popen(["ruby", "-e", 'p File.exist?("/private"); File.write("/private", "child")'], &:read)
 p File.read("/private")
 nested = 'GuestProcess.run("1")'
 p GuestProcess.run("$stderr.write(GuestProcess.run(#{nested.dump}).fetch(:stderr.to_s))").fetch("stderr").include?("nesting limit")
 `, Config{GuestProcesses: true})
	if err != nil || r.Status != 0 || r.Stdout != "\"false\\n\"\n\"parent\"\ntrue\n" {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = Run(context.Background(), `require "go_services"; GoServices.request(op: "ruby", payload: "MQ==")`, Config{})
	if err != nil || r.Status == 0 {
		t.Fatalf("unexpected child access %+v %v", r, err)
	}
}

func TestGuestAccount(t *testing.T) {
	r, err := Run(t.Context(), `$VERBOSE = true
 require "etc"
 account = Etc.getpwuid
 group = Etc.getgrgid
 raise unless account.uid == Process.uid && account.gid == Process.gid
 raise unless Etc.getpwnam(account.name) == account && Dir.home(account.name) == Dir.home
 raise unless Etc.getgrnam(group.name) == group && group.gid == account.gid
 raise unless Etc::Group.each.to_a == [group] && Etc::Passwd.each.to_a == [account]
 raise unless account.values_at(0, 1, 2, 3, 4) == [account.name, account.uid, account.gid, account.dir, account.shell]
 raise unless account.passwd == "*" && account.gecos == account.name
 raise unless account.age.zero? && account.quota.zero? && account.comment == "WASI #{account.name}"
 copy = Etc.getpwnam(account.name)
 copy.age, copy.quota, copy.comment = 42, 123, "edited"
 raise unless copy.to_h.values_at(:age, :quota, :comment) == [42, 123, "edited"]
 raise unless Etc.getpwuid == account
 Etc.setpwent
 raise unless Etc.getpwent == account && Etc.getpwent.nil?
 Etc.endpwent
 raise unless Etc.getpwent == account
 raise unless Etc.uname[:machine] == "wasm64" && Etc.confstr(Etc::CS_PATH).include?("/usr/local/bin")
 begin
   Dir.home("nonexistent")
   raise "accepted an unknown user"
 rescue ArgumentError
 end
`, Config{})
	if err != nil || r.Status != 0 || r.Stderr != "" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestGuestProcessMetadata(t *testing.T) {
	r, err := Run(t.Context(), `
 require "etc"
 %i[uid euid gid egid].each do |field|
   id = Process.public_send(field)
   setter = :"#{field}="
   raise unless Process.public_send(setter, id) == id
   account = %i[uid euid].include?(field) ? Etc.getpwuid(id) : Etc.getgrgid(id)
   raise unless Process.public_send(setter, account.name) == (field == :gid ? id : account.name)
   begin
     Process.public_send(setter, id+1)
     raise "changed guest identity"
   rescue Errno::EPERM
   end
 end
 child = spawn("ruby", "-e", "exit 0")
 raise unless Process.kill(0, child, Process.pid) == 2
 raise unless Process.getpgid(child) == Process.getpgrp
 raise unless Process.setpgid(0, 0) == 0
 raise unless Process.getpriority(Process::PRIO_PROCESS, 0).zero?
 raise unless Process.setpriority(Process::PRIO_PROCESS, child, 0).zero?
 raise unless Process.getrlimit(:CORE) == [0, 0]
 raise unless Process.setrlimit(Process::RLIMIT_CORE, 0).nil?
 begin
   Process.kill(:KILL, Process.pid)
   raise "accepted signal for the parent"
 rescue Errno::ESRCH, Errno::ENOTSUP
 end
 [-> { Process.kill(:TERM, child) }, -> { Process.setrlimit(:CORE, 1) },
  -> { Process.setpgid(child, child) }, -> { Process.setpriority(Process::PRIO_PROCESS, 0, -1) }].each do |call|
   begin
     call.call
     raise "accepted unsupported operation"
   rescue Errno::ENOTSUP, Errno::EPERM
   end
 end
 Process.wait(child)
 begin
   Process.kill(0, child)
   raise "child still present"
 rescue Errno::ESRCH
 end
`, Config{GuestProcesses: true})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}

func TestGuestChildTCP(t *testing.T) {
	r, err := Run(context.Background(), `
require "socket"
require "open3"
TCPServer.open("127.0.0.1", 0) do |server|
  worker = Thread.new do
    sock = server.accept
    sock.write(sock.read(70001).reverse)
    sock.close
  end
  script = <<~'RUBY'
    begin
      TCPSocket.new("192.0.2.1", ARGV.first.to_i)
      raise "unexpected external connection"
    rescue NotImplementedError
    end
    client = TCPSocket.new("localhost", ARGV.first.to_i)
    data = "a" * 70000 + "b"
    client.write(data)
    client.close_write
    raise "bad reply" unless client.read == data.reverse
    client.close
    puts "ok"
  RUBY
  out, err, status = Open3.capture3("ruby", "-rsocket", "-", server.local_address.ip_port.to_s, stdin_data: script)
  raise err unless status.success?
  print out
  worker.join
end
`, Config{GuestProcesses: true})
	if err != nil || r.Status != 0 || r.Stdout != "ok\n" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestGuestChildRelayCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	r, err := Run(ctx, `
require "go_services"
script = %q{require "go_services"; GoServices.request(op: "ruby", action: "socket", payload: "pending")}
reply = GoServices.request(op: "ruby", action: "start", payload: [script].pack("m0"))
puts reply.fetch("socket")
# End the evaluation without responding to the waiting child.
`, Config{GuestProcesses: true})
	if err != nil || r.Status != 0 || r.Stdout != "pending\n" || ctx.Err() != nil {
		t.Fatalf("%+v %v %v", r, err, ctx.Err())
	}
}

func TestGuestChildConfig(t *testing.T) {
	r, err := Run(context.Background(), `
require "open3"
File.write("/tmp/child.cnf", "guest")
File.write("/tmp/hidden", "private")
script = 'puts File.read(ENV.fetch("OPENSSL_CONF")), File.exist?("/tmp/hidden")'
out, err, status = Open3.capture3({"OPENSSL_CONF"=>"/tmp/child.cnf"}, "ruby", "-e", script)
raise err unless status.success?
print out
`, Config{GuestProcesses: true})
	if err != nil || r.Status != 0 || r.Stdout != "guest\nfalse\n" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestGuestLockLifetime(t *testing.T) {
	r, err := Run(t.Context(), `
require "monitor"
monitor = Monitor.new
cv = monitor.new_cond
monitor.enter
worker = Thread.new { monitor.enter; monitor.enter; cv.signal }
cv.wait
raise unless monitor.mon_owned? && !worker.alive?
monitor.exit

mutex = Mutex.new
[nil, 60].each do |timeout|
  worker = Thread.new do
    mutex.synchronize { [mutex.sleep(timeout), mutex.owned?] }
  end
  Thread.pass
  raise unless worker.stop? && worker.status == "sleep" && !mutex.locked?
  raise unless worker.wakeup.equal?(worker)
  elapsed, owned = worker.value
  raise unless owned && Integer === elapsed
  begin
    worker.wakeup
    raise "woke a terminated worker"
  rescue ThreadError
  end
end
worker = Thread.new { mutex.synchronize { [mutex.sleep(0.001), mutex.owned?] } }
raise unless worker.value == [nil, true]

worker = Thread.new { monitor.try_mon_enter; mutex.lock; Thread.pass }
Thread.pass
raise unless monitor.mon_locked? && mutex.locked?
worker.kill
raise if monitor.mon_locked? || mutex.locked?
`, Config{GuestProcesses: true})
	if err != nil || r.Status != 0 || r.Stderr != "" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestGuestGit(t *testing.T) {
	r, err := Run(t.Context(), `
require "tmpdir"
require "open3"
require "fileutils"
def git(dir, *args, success: true)
  out, err, status = Open3.capture3("git", *args, chdir: dir)
  raise "#{args.inspect}: #{err}" unless status.success? == success
  out
end
Dir.mktmpdir do |dir|
  src = dir + "/origin"
  dst = dir + "/copy"
  FileUtils.mkdir_p(src + "/sig")
  git(src, "init")
  git(src, "checkout", "-b", "main")
  file = "/sig/a.rbs"
  File.binwrite(src + file, "first")
  git(src, "add", ".")
  git(src, "commit", "-m", "one")
  first = git(src, "rev-parse", "HEAD").strip
  git(dir, "clone", src, dst)
  raise unless git(dst, "cat-file", "-p", first + ":sig/a.rbs") == "first"
  raise unless git(dst, "ls-tree", "--full-tree", "-dr", "--name-only", "-z", first, "sig") == "sig\0"
  File.binwrite(src + file, "second")
  git(src, "add", ".")
  git(src, "commit", "-m", "two")
  git(dst, "fetch", "origin")
  git(dst, "reset", "--hard", "refs/remotes/origin/main")
  raise unless File.binread(dst + file) == "second"
  File.binwrite(dst + file, "dirty")
  git(dst, "reset", "--hard", "HEAD")
  raise unless File.binread(dst + file) == "second"
  File.rename(dst + "/sig", dst + "/backup")
  File.symlink(src + "/sig", dst + "/sig")
  git(dst, "reset", "--hard", first, success: false)
  raise unless File.binread(src + file) == "second"
  git(dir, "clone", "https://example.invalid/repo", "other", success: false)
  git(dir, "clone", "--upload-pack=test", "other", success: false)
end
puts "ok"
`, Config{GuestProcesses: true})
	if err != nil || r.Status != 0 || r.Stdout != "ok\n" || r.Stderr != "" {
		t.Fatal(r, err)
	}
}

func TestChildWorkingDirectory(t *testing.T) {
	r, err := Run(t.Context(), `
require "tmpdir"
Dir.mktmpdir do |dir|
  Dir.chdir(dir) do
    File.write("old", "initial")
    File.write("shared", "mine")
    File.write("../private", "private")
    File.symlink("../private", "link")
    pid = spawn("ruby", "-e", <<~'RUBY')
      File.write("old", "updated")
      File.write("shared", "child")
      File.unlink("link")
      File.write("link", "bad")
      Dir.mkdir("out")
      File.binwrite("out/binary", "\0\xff")
      File.write("out/empty", "")
      File.symlink("old", "another")
      at_exit { File.write("out/end", "done") }
    RUBY
    File.write("shared", "parent")
    Process.wait(pid)
    raise unless $?.success? && File.read("old") == "updated" && File.read("shared") == "parent"
    raise unless File.symlink?("link") && File.read("link") == "private" && !File.exist?("another")
    raise unless File.binread("out/binary") == "\0\xff".b && File.zero?("out/empty") && File.read("out/end") == "done"
  end
end
puts "ok"
`, Config{GuestProcesses: true})
	if err != nil || r.Status != 0 || r.Stdout != "ok\n" || r.Stderr != "" {
		t.Fatal(r, err)
	}
}

func TestChildExec(t *testing.T) {
	r, err := Run(t.Context(), `
require "tmpdir"
require "open3"
Dir.mktmpdir do |dir|
  File.write(dir + "/Gemfile", "project")
  Dir.mkdir(dir + "/sub")
  script = 'File.write("../generated", File.read("../Gemfile")); print ENV["NAME"], ARGV, STDIN.read; warn "note"; exit 12'
  launch = 'Kernel.exec({"NAME"=>"child"}, ["/usr/local/bin/ruby", "ruby"], "-e", ARGV.first, "arg", close_others: false); abort "returned"'
  out, err, status = Open3.capture3("ruby", "-e", launch, script, chdir: dir + "/sub", stdin_data: "data")
  raise [out, err, status].inspect unless out == 'child["arg"]data' && err == "note\n" && status.exitstatus == 12
  raise unless File.read(dir + "/generated") == "project"
end
begin
  exec("/bin/sh", "-c", "exit 0")
  raise
rescue Errno::ENOENT
  puts "ok"
end
`, Config{GuestProcesses: true})
	if err != nil || r.Status != 0 || r.Stdout != "ok\n" || r.Stderr != "" {
		t.Fatal(r, err)
	}
}
