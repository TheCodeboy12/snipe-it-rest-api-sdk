package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"context"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

func main() {
	loadEnv()

	config := snipeitrestapisdk.NewConfig()
	client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

	request := snipeitrestapisdk1.HardwareIDCheckoutRequest{
		StatusID:         snipeitrestapisdk.Nullable[float64](float64(696)),
		CheckoutToType:   snipeitrestapisdk.Nullable[string]("user"),
		AssignedUser:     snipeitrestapisdk.Nullable[float64](float64(9959)),
		AssignedAsset:    snipeitrestapisdk.Nullable[float64](float64(760)),
		AssignedLocation: snipeitrestapisdk.Nullable[float64](float64(7745)),
		ExpectedCheckin:  snipeitrestapisdk.Nullable[string]("1958-09-04"),
		CheckoutAt:       snipeitrestapisdk.Nullable[string]("1967-09-16"),
		Name:             snipeitrestapisdk.Nullable[string]("string"),
		Note:             snipeitrestapisdk.Nullable[string]("string"),
	}

	response, err := client.SnipeItRestAPISDK1.HardwareIDCheckout(context.Background(), "id", request)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v", response)
}

func loadEnv() error {
	file, err := os.Open(".env")
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		os.Setenv(key, value)
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}
