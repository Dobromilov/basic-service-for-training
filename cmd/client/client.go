package main

import (
	"basic-service-for-training/proto/likes/v1"
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Подключение к gRPC серверу
	conn, err := grpc.Dial("localhost:8254",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Не удалось подключиться к серверу: %v", err)
	}
	defer conn.Close()

	// Создание клиента
	client := likev1.NewLikesServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Println("=== Тестирование gRPC Likes Service ===")
	fmt.Println()

	// 1. Создание лайка
	fmt.Println("1. Создание лайка...")
	createResp, err := client.CreateLike(ctx, &likev1.CreateLikeRequest{
		User:   "ivan",
		Target: "post-1",
	})
	if err != nil {
		log.Printf("Ошибка создания лайка: %v", err)
	} else {
		fmt.Printf("   ✓ Лайк создан: ID=%d, User=%s, Target=%s\n",
			createResp.Like.Id,
			createResp.Like.User,
			createResp.Like.Target)
	}

	// 2. Создание второго лайка
	fmt.Println("\n2. Создание второго лайка...")
	createResp2, err := client.CreateLike(ctx, &likev1.CreateLikeRequest{
		User:   "maria",
		Target: "post-2",
	})
	if err != nil {
		log.Printf("Ошибка создания лайка: %v", err)
	} else {
		fmt.Printf("   ✓ Лайк создан: ID=%d, User=%s, Target=%s\n",
			createResp2.Like.Id,
			createResp2.Like.User,
			createResp2.Like.Target)
	}

	// 3. Получение всех лайков
	fmt.Println("\n3. Получение всех лайков...")
	allResp, err := client.GetAllLikes(ctx, &likev1.GetAllLikesRequest{})
	if err != nil {
		log.Printf("Ошибка получения лайков: %v", err)
	} else {
		fmt.Printf("   ✓ Всего лайков: %d\n", len(allResp.Likes))
		for _, like := range allResp.Likes {
			fmt.Printf("     - ID=%d, User=%s, Target=%s\n",
				like.Id, like.User, like.Target)
		}
	}

	// 4. Получение лайка по ID
	fmt.Println("\n4. Получение лайка по ID=1...")
	getResp, err := client.GetLike(ctx, &likev1.GetLikeRequest{Id: 1})
	if err != nil {
		log.Printf("Ошибка получения лайка: %v", err)
	} else {
		fmt.Printf("   ✓ Лайк найден: ID=%d, User=%s, Target=%s\n",
			getResp.Like.Id,
			getResp.Like.User,
			getResp.Like.Target)
	}

	// 5. Обновление лайка
	fmt.Println("\n5. Обновление лайка ID=1...")
	updateResp, err := client.UpdateLike(ctx, &likev1.UpdateLikeRequest{
		Id:     1,
		User:   "ivan",
		Target: "post-3",
	})
	if err != nil {
		log.Printf("Ошибка обновления: %v", err)
	} else {
		fmt.Printf("   ✓ Лайк обновлен: ID=%d, Target=%s\n",
			updateResp.Like.Id,
			updateResp.Like.Target)
	}

	// 6. Удаление лайка
	fmt.Println("\n6. Удаление лайка ID=2...")
	deleteResp, err := client.DeleteLike(ctx, &likev1.DeleteLikeRequest{Id: 2})
	if err != nil {
		log.Printf("Ошибка удаления: %v", err)
	} else {
		fmt.Printf("   ✓ Лайк удален. Осталось лайков: %d\n", len(deleteResp.Likes))
	}

	// 7. Финальная проверка
	fmt.Println("\n7. Финальный список лайков...")
	finalResp, err := client.GetAllLikes(ctx, &likev1.GetAllLikesRequest{})
	if err != nil {
		log.Printf("Ошибка получения лайков: %v", err)
	} else {
		fmt.Printf("   ✓ Всего лайков: %d\n", len(finalResp.Likes))
		for _, like := range finalResp.Likes {
			fmt.Printf("     - ID=%d, User=%s, Target=%s\n",
				like.Id, like.User, like.Target)
		}
	}

	fmt.Println("\n=== Тестирование завершено успешно! ===")
}
