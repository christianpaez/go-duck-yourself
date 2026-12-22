require 'optparse'

options = {
  verbose: false
}

OptionParser.new do |opts|
  opts.banner = 'Usage: ruby cli.rb [opts] [arguments]'

  opts.on('-v', '--verbose', 'Enable verbose output') do
    options[:verbose] = true
  end

  opts.on('-h', '--help', 'Show help') do
    puts opts
    exit 0
  end
end.parse!

puts "\nCLI config:"
puts "Arguments: #{ARGV.inspect}"
puts "Verbose: #{options[:verbose]}"
puts "Environment: #{ENV.fetch('APP_ENV', 'not set')}"

begin
  sleep 100_000
rescue Interrupt
  puts "\nInterrupted by user..."
  exit 130
end
