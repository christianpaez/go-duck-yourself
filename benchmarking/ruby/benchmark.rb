require 'benchmark'
require 'json'
require 'objspace'

DATA =  File.read('../data.json')
GC.start

def process
  records = JSON.parse(DATA)

  active_records = records.select { |record| record['active'] }

  average = active_records.sum { |record| record['score'] } / active_records.size

  JSON.generate({
                  count: active_records.size,
                  average_score: average,
                  records: active_records
                })
end

before = GC.stat

iterations = 10

time = Benchmark.measure do
  iterations.times { process }
end

after = GC.stat
puts "Average: #{time.real / iterations} seconds"
puts "Allocated objects per process: #{(after[:total_allocated_objects] - before[:total_allocated_objects]) / iterations}"
puts "Freed objects per process: #{(after[:total_freed_objects] - before[:total_freed_objects]) / iterations}"
puts "Memory used: #{ObjectSpace.memsize_of_all} bytes"
