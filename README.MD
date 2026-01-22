To make everything in time i will write a very quick description. 
Auth key is taken from env variables, so we have to expose it first. 
Application has client, that will be used to connect to the external api, fetch data process, validate it and save to the output json. 

we respect timeout 429 status, and even look for retry after header, i have managed to write one quick and easy test. 
i have tried to create two workers that would fetch data each 30seconds and 5 minutes. 

application working with go run main.go




MY question to chat gpt 

main.go:5:2: package main/client is not in std (/opt/homebrew/opt/go/libexec/src/main/client) error, that i missed

