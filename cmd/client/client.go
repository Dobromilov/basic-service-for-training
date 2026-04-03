package main

import (
	"basic-service-for-training/proto/orders/v1"
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Подключение к gRPC серверу
	conn, err := grpc.Dial("localhost:8262",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Не удалось подключиться к серверу: %v", err)
	}
	defer conn.Close()

	// Создание клиента
	client := orderv1.NewOrdersServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Println("=== Тестирование gRPC Orders Service ===")
	fmt.Println()

	// 1. Создание заказа
	fmt.Println("1. Создание заказа...")
	createResp, err := client.CreateOrder(ctx, &orderv1.CreateOrderRequest{
		Customer: "Иван Петров",
		Product:  "Ноутбук",
		Quantity: 1,
		Priority: 5,
	})
	if err != nil {
		log.Printf("Ошибка создания заказа: %v", err)
	} else {
		fmt.Printf("   ✓ Заказ создан: ID=%d, Customer=%s, Product=%s, Priority=%d\n",
			createResp.Order.Id,
			createResp.Order.Customer,
			createResp.Order.Product,
			createResp.Order.Priority)
	}

	// 2. Создание второго заказа
	fmt.Println("\n2. Создание второго заказа...")
	createResp2, err := client.CreateOrder(ctx, &orderv1.CreateOrderRequest{
		Customer: "Мария Сидорова",
		Product:  "Телефон",
		Quantity: 2,
		Priority: 3,
	})
	if err != nil {
		log.Printf("Ошибка создания заказа: %v", err)
	} else {
		fmt.Printf("   ✓ Заказ создан: ID=%d, Customer=%s, Product=%s, Priority=%d\n",
			createResp2.Order.Id,
			createResp2.Order.Customer,
			createResp2.Order.Product,
			createResp2.Order.Priority)
	}

	// 3. Получение всех заказов
	fmt.Println("\n3. Получение всех заказов...")
	allResp, err := client.GetAllOrders(ctx, &orderv1.GetAllOrdersRequest{})
	if err != nil {
		log.Printf("Ошибка получения заказов: %v", err)
	} else {
		fmt.Printf("   ✓ Всего заказов: %d\n", len(allResp.Orders))
		for _, order := range allResp.Orders {
			fmt.Printf("     - ID=%d, Customer=%s, Product=%s, Priority=%d\n",
				order.Id, order.Customer, order.Product, order.Priority)
		}
	}

	// 4. Получение заказа по ID
	fmt.Println("\n4. Получение заказа по ID=1...")
	getResp, err := client.GetOrder(ctx, &orderv1.GetOrderRequest{Id: 1})
	if err != nil {
		log.Printf("Ошибка получения заказа: %v", err)
	} else {
		fmt.Printf("   ✓ Заказ найден: ID=%d, Customer=%s, Priority=%d\n",
			getResp.Order.Id,
			getResp.Order.Customer,
			getResp.Order.Priority)
	}

	// 5. Обновление заказа
	fmt.Println("\n5. Обновление заказа ID=1...")
	updateResp, err := client.UpdateOrder(ctx, &orderv1.UpdateOrderRequest{
		Id:       1,
		Customer: "Иван Петров",
		Product:  "Ноутбук Dell",
		Quantity: 1,
		Priority: 8,
	})
	if err != nil {
		log.Printf("Ошибка обновления: %v", err)
	} else {
		fmt.Printf("   ✓ Заказ обновлен: ID=%d, Product=%s, Priority=%d\n",
			updateResp.Order.Id,
			updateResp.Order.Product,
			updateResp.Order.Priority)
	}

	// 6. Удаление заказа
	fmt.Println("\n6. Удаление заказа ID=2...")
	deleteResp, err := client.DeleteOrder(ctx, &orderv1.DeleteOrderRequest{Id: 2})
	if err != nil {
		log.Printf("Ошибка удаления: %v", err)
	} else {
		fmt.Printf("   ✓ Заказ удален. Осталось заказов: %d\n", len(deleteResp.Orders))
	}

	// 7. Финальная проверка
	fmt.Println("\n7. Финальный список заказов...")
	finalResp, err := client.GetAllOrders(ctx, &orderv1.GetAllOrdersRequest{})
	if err != nil {
		log.Printf("Ошибка получения заказов: %v", err)
	} else {
		fmt.Printf("   ✓ Всего заказов: %d\n", len(finalResp.Orders))
		for _, order := range finalResp.Orders {
			fmt.Printf("     - ID=%d, Customer=%s, Product=%s, Priority=%d\n",
				order.Id, order.Customer, order.Product, order.Priority)
		}
	}

	fmt.Println("\n=== Тестирование завершено успешно! ===")
}
