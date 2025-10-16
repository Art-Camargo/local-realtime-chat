package server

import (
	"net"
	"slices"
	"sync"
)

type Room struct {
	clients []net.Conn;
	clients_count int;
	key string;
	mutex sync.Mutex;
}

func RunRoomForever(r *Room) {
	// Esta função agora só gerencia o ciclo de vida da sala
	// As mensagens são tratadas por goroutines individuais por cliente
	select {} // Mantém a goroutine viva
}

func (r *Room) HandleClient(client net.Conn, identifier string) {
	defer func() {
		r.RemoveClient(client)
		client.Close()
	}()
	
	buffer := make([]byte, 1024)
	for {
		n, err := client.Read(buffer)
		if err != nil {
			break
		}
		message := "[" + identifier + "]" + " " +  string(buffer[:n]) 
		r.BroadcastMessage(client, message)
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

func (r *Room) RemoveClient(clientToRemove net.Conn) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	
	for i, client := range r.clients {
		if client == clientToRemove {
			r.clients = slices.Delete(r.clients, i, i+1)
			r.clients_count--
			break
		}
	}
}
