require 'rake'

task = Rake::Task.define_task(:build) { @runs = @runs.to_i + 1 }
2.times { task.invoke }
raise 'unexpected result' unless @runs == 1
