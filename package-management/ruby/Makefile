.PHONY: init run clean

init:
	bundle init
	bundle add uuid
	bundle install

run:
	bundle exec ruby main.rb

clean:
	rm -f Gemfile.lock Gemfile
