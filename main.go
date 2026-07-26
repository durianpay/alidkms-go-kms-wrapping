package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/openbao/go-kms-wrapping/plugin/v2"
	wrapping "github.com/openbao/go-kms-wrapping/v2"

	"github.com/durianpay/alidkms-go-kms-wrapping/alidkms"
)

type TestJson struct {
	Plaintext string            `json:"plaintext"`
	Config    map[string]string `json:"config"`
}

func main() {
	input := flag.String("test-file", "", "json file to test")
	flag.Parse()

	if *input != "" {
		filename := *input
		jsonBytes, err := os.ReadFile(filename)
		if err != nil {
			log.Fatalf("Error reading file: %v", err)
		}

		var jsonData TestJson
		err = json.Unmarshal(jsonBytes, &jsonData)
		if err != nil {
			log.Fatalf("Error parsing json: %v", err)
		}

		config := wrapping.WithConfigMap(jsonData.Config)
		ctx := context.Background()

		testWrapper := alidkms.NewWrapper()

		fmt.Println("Setting up Wrapper...")
		_, err = testWrapper.SetConfig(ctx, config)
		if err != nil {
			log.Fatalf("Error set config: %v", err)
		}

		fmt.Println("Encrypting string...")
		testBlob, err := testWrapper.Encrypt(ctx, []byte(jsonData.Plaintext))
		if err != nil {
			log.Fatalf("Error encrypt string: %v", err)
		}

		fmt.Println("Decrypting string...")
		testPlaintext, err := testWrapper.Decrypt(ctx, testBlob)
		if err != nil {
			log.Fatalf("Error decrypt string: %v", err)
		}

		if string(testPlaintext) != jsonData.Plaintext {
			log.Fatalf("Error comparing plain text : %s - %s", testPlaintext, jsonData.Plaintext)
		}

		fmt.Println("Test done!")

		return
	}

	plugin.Serve(&plugin.ServeOpts{
		WrapperFactoryFunc: func() wrapping.Wrapper {
			return alidkms.NewWrapper()
		},
	})
}
