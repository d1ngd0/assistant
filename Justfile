# test runs the unit tests for the application.
test:
    go test ./...

# build first runs the tests, and then builds the binary.
build: test
    mkdir -p out/
    go build -o out/humain ./bin

client:
    mkdir -p out/
    cd cli && go build -o ../out/hum .

install: build client
    mkdir -p ~/.config/hum
    cp ./cli/config.yaml ~/.config/hum/config.yaml
    sudo cp ./out/humain /usr/local/bin/humain
    sudo cp ./out/hum /usr/local/bin/hum

go-update:
    go mod tidy && go get -u ./...
    cd cli && go mod tidy && go get -u ./...
    

# run will build and run the application
# Source - https://stackoverflow.com/a/34672970
# Posted by Gary van der Merwe, modified by community. See post 'Timeline' for change history
# Retrieved 2026-10-19, License - CC BY-SA 3.0
run:
    #!/bin/sh

    sigint_handler()
    {
      kill $PID
      exit
    }

    trap sigint_handler EXIT

    while true; do
      just build
      ./out/humain &
      PID=$!
      inotifywait -e modify -e move -e create -e delete -e attrib -r `pwd`
      kill $PID
    done
