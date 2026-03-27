package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	pb "client/gen" 
)

func clearConsole() {
	if runtime.GOOS == "windows" {
		exec.Command("cmd", "/c", "cls").Run()
	} else {
		exec.Command("clear").Run()
	}
}

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewChatServiceClient(conn)
	stream, err := client.ChatStream(context.Background())
	if err != nil {
		log.Fatalf("failed to open stream: %v", err)
	}

	fmt.Print("Nickname: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	username := scanner.Text()

	stream.Send(&pb.Message{User: username, Text: "присоединился(ась) к чату"})
	
	clearConsole()
	fmt.Println("=== Welcome to the CUM ZONE ===")

	// читаю
	go func() {
		for {
			in, err := stream.Recv()
			if err != nil { return }
			
			t := "00:00"
			if in.CreatedAt != nil {
				t = in.CreatedAt.AsTime().Local().Format("15:04:05")
			}
			
			if in.ToUser != "" {
				//тут типо в лс сообщение
				fmt.Printf("\r\033[K[%s] [ЛС от %s]: %s\n> ", t, in.User, in.Text)
			} else {
				//тут в общий сообщение
				fmt.Printf("\r\033[K[%s] [%s]: %s\n> ", t, in.User, in.Text)
			}
		}
	}()

	fmt.Println("Чат открыт! Для ЛС пишите: @имя сообщение")
	
	// отправляю
	for {
		fmt.Print("> ")
		if !scanner.Scan() { break }
		text := scanner.Text()

		var toUser string
		// лс писать так: @nickname message
		if strings.HasPrefix(text, "@") {
			parts := strings.SplitN(text[1:], " ", 2)
			if len(parts) == 2 {
				toUser = parts[0]
				text = parts[1]
			}
		}

		err = stream.Send(&pb.Message{
			User:   username,
			Text:   text,
			ToUser: toUser,
		})
		if err != nil {
			log.Printf("Ошибка отправки: %v", err)
			break
		}
	}
}
//для запуска: go run client.go