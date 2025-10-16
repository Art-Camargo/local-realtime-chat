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
		buffer := make([]byte, 1024);
		for _, client := range r.GetClients() {
			n, err := client.Read(buffer);
			if err != nil {
				continue;
			}
			message := string(buffer[:n]);
			r.BroadcastMessage(client, message);
		}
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

func (r *Room) BroadcastMessage(sender net.Conn, message string) {
	r.mutex.Lock();
	defer r.mutex.Unlock();
	for _, client := range r.clients {
		if client != sender {
			client.Write([]byte(message));
		}
	}
}
