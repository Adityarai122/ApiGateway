package main

import (
	"context"
	// "fmt"
	"net/http"

	// "sync"
	// "time"

	proto "github.com/aditya/unaryProject/protoc"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

//client ka gollabal varibale
var UserClient proto.ExampleClient
var PaymentClient proto.ExampleClient

func main() {
    // Connect to User server
    userConn, err := grpc.NewClient("localhost:9000", grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        panic(err)
    }
    UserClient = proto.NewExampleClient(userConn)

    // Connect to Payment server
    paymentConn, err := grpc.NewClient("localhost:9001", grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        panic(err)
    }
    PaymentClient = proto.NewExampleClient(paymentConn)

    // Gin router
    r := gin.Default()
    r.GET("/user", UserHandler)
    r.GET("/payment", PaymentHandler)
    r.Run(":8080")
}

func UserHandler(c *gin.Context) {
    message := c.Param("message")
    req := &proto.HelloRequest{Name: message}

    res, err := UserClient.ServerReply(context.TODO(), req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "service": "user",
        "message": res.Message,
    })
}

func PaymentHandler(c *gin.Context) {
    message := c.Param("message")
    req := &proto.HelloRequest{Name: message}

    res, err := PaymentClient.ServerReply(context.TODO(), req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "service": "payment",
        "message": res.Message,
    })
}



//without api direct server to server
// func main(){
// 	conn,err:=grpc.NewClient("localhost:9000",grpc.WithTransportCredentials(insecure.NewCredentials()))
// 	if err!=nil{
// 		panic(err)
// 	}
// 	client:=proto.NewExampleClient(conn)
// 	req:=&proto.HelloRequest{Name:"hello from clinet"}
// 	var wg sync.WaitGroup
// 	wg.Add(1)
// 	fmt.Println("start",time.Now().Second())
// 	go func(){
// 			defer wg.Done()
// 			defer fmt.Printf("client finished\n")
// 			res,err:=client.ServerReply(context.TODO(),req)
// 			if err!=nil{
// 			panic(err)
// 	}
// 	fmt.Println(res.Message)
// 	}()
// 	wg.Wait()
// }