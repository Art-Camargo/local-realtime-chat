package main

import "chat/server"

const number_of_rooms = 5;

func main() {
	server.Run(number_of_rooms)
}