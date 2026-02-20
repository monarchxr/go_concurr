package main

import "fmt"
import "time"
import "math/rand"
import "sync"

type Order struct{
	ID int
	Status string
	mu sync.Mutex
}

// var(
// 	totalUpdates int
// 	updateMutex sync.Mutex
// )

func main(){
	// orders := generateOrders(20)

	var wg sync.WaitGroup
	wg.Add(3)

	orderCh := make(chan *Order, 20)
	processedCh := make(chan *Order, 20)

	go func(){
		defer wg.Done()
		for _, order:= range generateOrders(20){
			orderCh <- order
		}

		close(orderCh)	//without this the processing results in deadlock, due to receivers waiting for data forever

		fmt.Println("Generated orders")
	}()
	
	go processOrders(orderCh, processedCh, &wg)

	// for i:=0; i<3; i++{
	// 	go func(){
	// 		defer wg.Done()
	// 		for _,order := range orders{
	// 			updateOrderStatus(order)
	// 		}
	// 	}()
	// }
	
	go func(){
		defer wg.Done()

		for{
			select{
			case processedOrder, ok := <-processedCh:
				if !ok{
					fmt.Println("Process channel closed")
					return
				}
				fmt.Printf("Processed order %d with status: %s\n", processedOrder.ID, processedOrder.Status)
			
			case <- time.After(10*time.Second):
				fmt.Println("Timeout waiting for operations")
				return
			}
		}
	}()

	// go func(){
	// 	defer wg.Done()
	// 	reportOrderStatus(orders)
	// }()

	wg.Wait()

	// reportOrderStatus(orders)

	fmt.Println("All operations completed")
	// fmt.Printf("Total updates: %d\n", totalUpdates)
}

// func updateOrderStatus(order *Order){
// 	order.mu.Lock()
// 	time.Sleep(
// 		time.Duration(rand.Intn(300))*time.Millisecond,
// 	)

// 	status := []string{"Processing", "Shipped", "Delivered"}[rand.Intn(3)]
// 	order.Status = status

// 	fmt.Printf("Updated order %d status: %s\n", order.ID, status)
// 	order.mu.Unlock()

// 	updateMutex.Lock()
// 	defer updateMutex.Unlock()
// 	currUpdates := totalUpdates
// 	time.Sleep(20*time.Millisecond)
// 	totalUpdates = currUpdates + 1
// }

func processOrders(inputCh <-chan *Order, outCh chan<- *Order,wg *sync.WaitGroup){
	
	defer func(){
		wg.Done()
		close(outCh)
	}()

	for order:= range inputCh{
		time.Sleep(
			time.Duration(rand.Intn(500))*time.Millisecond,
		)

		order.Status = "Processed"
		outCh <- order

		// fmt.Printf("Processing order %d\n", order.ID)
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