package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {

	http.HandleFunc("/demo", demoHandler)

	log.Println("Server is staring ...")
	err := http.ListenAndServe(":8080", nil) //nil -> [DefaultServeMux]
	if err != nil {
		log.Fatal("Server error: ", err) //os.Exit
	}
}

func demoHandler(write http.ResponseWriter, read *http.Request) {
	log.Printf("%+v", read)
	if read.Method != http.MethodGet {
		http.Error(write, "Phuong thuc khong hop le", http.StatusMethodNotAllowed)
		return
	}

	respone := map[string]string{
		"message": "Chao mung cac ban tu hoc cham chi",
		"info":    "DEV npbtruong",
	}

	write.Header().Set("Content-Type", "application/json")
	write.Header().Set("X-course", "Lap trinh Golang")

	/* Cách trả về mã hóa kiểu json cách này dài ko sài
	data, err := json.Marshal(respone)
	if err != nil {
		http.Error(write, "Loi ma hoa JSON", http.StatusInternalServerError)
		return
	}
	write.Write(data)
	*/

	json.NewEncoder(write).Encode(respone)

}
