package main

import "fmt"
import "time"
import "math/rand"
import "sync"

type Order struct{
	ID int
	Status string
}

func main(){
	orders := generateOrders(20)

	var wg sync.WaitGroup
	wg.Add(2)
	
	go func(){
		defer wg.Done()
		processOrders(orders)
	}()

	go func(){
		defer wg.Done()
		updateOrderStatus(orders)
	}()

	// go func(){
	// 	defer wg.Done()
	// 	reportOrderStatus(orders)
	// }()

	wg.Wait()

	reportOrderStatus(orders)

	fmt.Println("all ops completed")
}

func updateOrderStatus(orders []*Order){
	for _, order := range orders{
		time.Sleep(
			time.Duration(rand.Intn(500))*time.Millisecond,
		)

		status := []string{"Processing", "Shipped", "Delivered"}[rand.Intn(3)]
		order.Status = status

		fmt.Printf("Updated order %d status: %s\n", order.ID, status)
	}
}

func processOrders(orders []*Order){
	for _, order := range orders{
		time.Sleep(
			time.Duration(rand.Intn(500))*time.Millisecond,
		)

		fmt.Printf("Processing order %d\n", order.ID)
	}
}

func generateOrders(count int) []*Order{
	orders := make([]*Order, count)

	for i:=0; i<count; i++{
		orders[i] = &Order{ID:i+1, Status:"Pending"}
	}

	return orders
}

func reportOrderStatus(orders []*Order){

	time.Sleep(1*time.Second)

	fmt.Println("---Order Status Report---\n")

	for _, order := range orders{
		fmt.Printf("Order %d: %s\n", order.ID, order.Status)
	}

	fmt.Println("-------------------------\n")
}