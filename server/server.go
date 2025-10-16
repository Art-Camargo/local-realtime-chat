package server

import (
	"net"
)

func Run(number_of_rooms int) {
	conn, _err := net.Listen("tcp", ":8000");
	if _err != nil {
		panic(_err);
	}
	println("Servidor rodando na porta 8000");
	defer conn.Close();
	rooms := make([]*Room, number_of_rooms);
	for i := range number_of_rooms {
		room_key := GenerateRoomKey(65 + i);
		room := CreateRoom(room_key);
		rooms[i] = room;
		go RunRoomForever(room);
	}

	for {
		client, err := conn.Accept();
		if err != nil {
			continue;
		}

		client.Write([]byte("Digite o código da sala: "))
		buffer := make([]byte, 64);
		n, _ := client.Read(buffer);
		if n == 0 {
			client.Close();
			continue;
		}
		room_key := string(buffer[:n-1]);

		var selected_room *Room = nil;
		for _, room := range rooms {
			if room.GetKey() == room_key {
				selected_room = room;
				break;
			}
		}
		
		if selected_room == nil {
			client.Write([]byte("Código de sala inválido. Conexão encerrada.\n"))
			client.Close();
			continue;
		}

		selected_room.mutex.Lock();
		selected_room.clients = append(selected_room.clients, client);
		selected_room.clients_count += 1;
		selected_room.mutex.Unlock();
		client.Write([]byte("Conectado à sala " + room_key + "\n"));

		client.Write([]byte("Digite seu nome: "));
		name_buffer := make([]byte, 64);
		name_n, _ := client.Read(name_buffer);
		if name_n == 0 {
			client.Close();
			continue;
		}
		client_name := string(name_buffer[:name_n-1]);
		
		client.Write([]byte("Bem-vindo ao chat, " + client_name + "! Digite suas mensagens abaixo:\n"));

		go selected_room.HandleClient(client, client_name);	
	}
}