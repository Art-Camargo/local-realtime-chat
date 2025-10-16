package server

import "net"

type Room struct {
	clients []net.Conn;
	clients_count int;
	key string;
}

func CreateRoom(key string) *Room {
	return &Room{
		clients: make([]net.Conn, 0),
		clients_count: 0,
		key: key,
	}
}

func (r *Room) GetKey() string {
	return r.key;
}

func (r *Room) GetClients() []net.Conn {
	return r.clients;
}

