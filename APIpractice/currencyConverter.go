package APIpractice

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
)

type Convert struct {
	ConversionRates map[string]float64 `json:"conversion_rates"`
}

func CurrencyConverter() {
	//length of arguements less then 4
	if len(os.Args) < 4 {
		fmt.Println("go run main.go<from><to><amount>")
		return
	}
	//arg[1] to be currency converted from
	from := os.Args[1]
	//arg[2] to be currency converted to
	to := os.Args[2]
	//arg[3] amount to be converted
	amount, err := strconv.ParseFloat(os.Args[3], 64)
	if err != nil {
		fmt.Println("Error Amount:", err)
		return
	}

	url := fmt.Sprintf("https://v6.exchangerate-api.com/v6/8c81dd5f7ed6fe2c3282661c/latest/%s", from)
	//Reading URL
	res, err := http.Get(url)
	if err != nil {
		fmt.Println("Error Getting:", err)
		return
	}
	//check if status OK (200)
	if res.StatusCode != http.StatusOK {
		fmt.Println("Error status.")
		return
	}
	//Decode JSON-->Go
	var data Convert
	err1 := json.NewDecoder(res.Body).Decode(&data)
	if err1 != nil {
		fmt.Println("Error Decoding:", err)
		return
	}
	//Conversion Rate
	rate, ok := data.ConversionRates[to]
	if !ok {
		fmt.Println("Error converting:", to)
		return
	}
	//Final output
	converted := amount * rate
	fmt.Printf("%.2f %s == %s--%.2f", amount, from, to, converted)

	//Hit() reads the body of the URL
	// Hit()
}

func Hit() {

	url := "https://v6.exchangerate-api.com/v6/8c81dd5f7ed6fe2c3282661c/latest/USD"

	res, err := http.Get(url)
	if err != nil {
		fmt.Println("Error getting:", err)
		return
	}
	defer res.Body.Close()

	res2, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error Reading:", err)
		return
	}
	fmt.Println(string(res2))
}
