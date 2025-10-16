package server

import (
	"net"
	"sync"
)

type Room struct {
	clients []net.Conn;
	clients_count int;
	key string;
	mutex sync.Mutex;
}


func RunRoomForever(r *Room) {
	for {
		// keep the room alive
	}
} 

func CreateRoom(key string) *Room {
	return &Room{
		clients: make([]net.Conn, 0),
		clients_count: 0,
		key: key,
	}
}

func GenerateRoomKey(index int) string {
	return "room_" + string(rune(index)) + "_key";
}

func (r *Room) GetKey() string {
	return r.key;
}

func (r *Room) GetClients() []net.Conn {
	return r.clients;
}

