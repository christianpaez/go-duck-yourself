require 'optparse'

options = {
  verbose: false
}

OptionParser.new do |options|
  options.banner = 'Usage: ruby cli.rb [options] [arguments]'

  options.on('-v', '--verbose', 'Enable verbose output') do
    options[:verbose] = true
  end

  options.on('-h', '--help', 'Show help') do
    puts options
    exit 0
  end
end.parse!

puts "\nCLI config:"
puts "Verbose: #{options[:verbose]}"

begin
  sleep 100_000
rescue Interrupt
  puts '\nInterrupted by user...'
  exit 130
end
