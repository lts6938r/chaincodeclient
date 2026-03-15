package main

import (
	"fmt"

	"github.com/hyperledger/fabric-gateway/pkg/client"
)


func TrustEvaluationTest(chaincodeName string,network *client.Network) {
	
	contract := network.GetContract(chaincodeName)

	// 1. Submit the InitLedger transaction
	fmt.Println("\n--> Submitting InitLedger transaction...")
	_, err := contract.SubmitTransaction("InitLedger")
	if err != nil {
		fmt.Printf("Failed to submit transaction (InitLedger): %v\n", err)
		// Don't return here so we can continue to the next steps
	}

	// 2. Submit UpdateTrustScore transaction for a device
	fmt.Println("\n--> Submitting UpdateTrustScore transaction for device1...")
	deviceID := "device1"
	behaviorScore := 0.9  // Simulate a good behavior score
	interactionScore := 0.8 // Simulate a good interaction score
	resourceScore := 0.7   // Simulate a good resource score

	_, err = contract.SubmitTransaction("UpdateTrustScore", deviceID, fmt.Sprintf("%.2f", behaviorScore), fmt.Sprintf("%.2f", interactionScore), fmt.Sprintf("%.2f", resourceScore))
	if err != nil {
		fmt.Printf("Failed to submit transaction (UpdateTrustScore): %v\n", err)
	}

	// 3. Query the updated trust score
	fmt.Println("\n--> Querying trust score for device1...")
	result, err := contract.EvaluateTransaction("QueryTrustScore", deviceID)
	if err != nil {
		fmt.Printf("Failed to evaluate transaction (QueryTrustScore): %v\n", err)
	} else {
		fmt.Printf("Query result for device '%s': %s\n", deviceID, string(result))
	}
	
	// 4. Submit another UpdateTrustScore transaction to simulate a malicious behavior
	fmt.Println("\n--> Submitting another UpdateTrustScore transaction to simulate malicious behavior...")
	badBehaviorScore := 0.2 // A low score indicating malicious behavior
	_, err = contract.SubmitTransaction("UpdateTrustScore", deviceID, fmt.Sprintf("%.2f", badBehaviorScore), fmt.Sprintf("%.2f", interactionScore), fmt.Sprintf("%.2f", resourceScore))
	if err != nil {
		fmt.Printf("Failed to submit transaction (UpdateTrustScore) for malicious behavior: %v\n", err)
	}
	
	// 5. Query the trust score again to see the updated value
	fmt.Println("\n--> Querying trust score again for device1...")
	result, err = contract.EvaluateTransaction("QueryTrustScore", deviceID)
	if err != nil {
		fmt.Printf("Failed to evaluate transaction (QueryTrustScore): %v\n", err)
	} else {
		fmt.Printf("Query result for device '%s' (after bad behavior): %s\n", deviceID, string(result))
	}
}

func main() {
	gateway,  err := getGateway()
	if err != nil {
		fmt.Printf("Failed to get gateway: %v\n", err)
		return
	}
	defer closeGateway()

	network := gateway.GetNetwork(channelName)
	TrustEvaluationTest("trustchaincode", network)
}
