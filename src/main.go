package main

import (
	//"fmt"
	"github.com/gin-gonic/gin"
	"github.com/mbasri/car-lifecycle-manager/internal/handlers"
	
	//"github.com/mbasri/car-lifecycle-manager/internal/models/data"
)

const (
	port = ":8080"
)

func main(){
	router := gin.Default()
	router.GET("/cars", handlers.GetCarHandler)
	router.POST("/cars", handlers.NewCarHandler)

	router.Run(port)
}

// func main()  {
// 	c := []data.Car{
// 		{
// 			Constructor: "Renault",
// 			Model: "Clio",
// 		},
// 		{
// 			Constructor: "Peugeot",
// 			Model: "208",
// 		},
// 	}
// 	fmt.Println(c)

// 	t, err := data.NewCar("Renault", "toto")
// 	if err != nil {
// 		err := fmt.Errorf("Error creating car: %v", err)
// 		fmt.Println(err.Error())
// 	} else {
// 		fmt.Println(t)
// 	}

// 	err = t.UpdateConstructor("Peugeot")
// 	if err != nil {
// 		fmt.Println(err.Error())
// 	}
// 	err = t.UpdateModel("cv5")
// 	if err != nil {
// 		fmt.Println(err.Error())
// 	}
// 	fmt.Println(t)
// }