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
  puts "\nUser input"
  puts 'Please enter your name:'
  name = $stdin.gets.strip
  if name.empty?

    puts 'Invalid input, exiting...'
    exit 1
  end
  puts "Hello #{name.capitalize}"

  puts "\nMultiple choice"
  choices = %w[Ruby Golang Clang Lua]

  choices.each_with_index do |choice, index|
    puts "#{index + 1}. #{choice}"
  end

  print '> '

  selection = $stdin.gets.strip.to_i

  if selection.between?(1, choices.length)
    puts "Selection -> #{choices[selection - 1]}"
  else
    puts 'Invalid choice, exiting...'
    exit 1
  end

  puts "\nConfirmation"
  print 'Do you want to continue(y/n)?:'
  answer = $stdin.gets.strip.downcase

  if %w[y yes].include?(answer)

    10.times do |index|
      print "\rProgress: #{(index + 1) * 10}%"
      sleep 0.3
    end
    puts "\nFinished"
  else
    puts "\nExiting..."
  end
rescue Interrupt
  puts "\nInterrupted by user..."
  exit 130
end
