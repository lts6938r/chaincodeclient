package main

import (
	"crypto/x509"
	"fmt"
	"os"
	"path"
	"sync"
	"time"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-gateway/pkg/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

const (
	mspID         = "Org1MSP"
	tlsCertPath   = "./config/ca.crt"
	peerEndpoint  = "192.168.126.131:7051"
	gatewayPeer   = "peer0.org1.example.com"
	certPath     = "./config/testuser-msp/signcerts/cert.pem"
	keyPath      = "./config/testuser-msp/keystore/"
	channelName   = "mychannel"     
)
var (
	once sync.Once
	connectionInstance *grpc.ClientConn
	gatewayInstance *client.Gateway
	gatewayErr error
)

func getGateway() (*client.Gateway,error) {
	once.Do(func() {
	connectionInstance, err := newGrpcConnection(tlsCertPath, peerEndpoint, gatewayPeer)
	if err != nil {
		fmt.Printf("Failed to create gRPC connection for Org1: %v\n", err)
		gatewayErr = err
		return
	}
	// defer cc.Close()

	id, err := newIdentity(certPath, mspID)
	if err != nil {
		fmt.Printf("Failed to create identity for Org1 : %v\n",  err)
		gatewayErr = err
		return

	}

	signer, err := newSign(keyPath)
	if err != nil {
		fmt.Printf("Failed to create signer for Org1 : %v\n",  err)
		gatewayErr = err
		return 

	}

	gatewayInstance, err = client.Connect(
		id,
		client.WithSign(signer),
		client.WithClientConnection(connectionInstance),
		client.WithEvaluateTimeout(5*time.Second),
		client.WithEndorseTimeout(15*time.Second),
		client.WithSubmitTimeout(5*time.Second),
	)
	if err != nil {
		fmt.Printf("Failed to connect to gateway for Org1 : %v\n",  err)
		gatewayErr = err
		return 

	}
	})	
	if gatewayErr != nil {
		return nil,gatewayErr
	}
	return gatewayInstance,nil
}
func closeGateway() {
	if gatewayInstance != nil {
		gatewayInstance.Close()
	}
	if connectionInstance != nil {
		connectionInstance.Close()
	}
}

// newGrpcConnection creates a gRPC connection to the peer.
func newGrpcConnection(tlsCertPath, peerEndpoint, gatewayPeer string) (*grpc.ClientConn, error) {
	certificate, err := loadCertificate(tlsCertPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load TLS certificate: %w", err)
	}

	// Create a tls certificate pool
	certPool := x509.NewCertPool()
	certPool.AddCert(certificate)
	transportCredentials := credentials.NewClientTLSFromCert(certPool, gatewayPeer)

	return grpc.NewClient(fmt.Sprintf("dns:///%s", peerEndpoint), grpc.WithTransportCredentials(transportCredentials))
}

// newIdentity creates a client identity for this gateway connection using a certificate.
func newIdentity(certPath, mspID string) (*identity.X509Identity, error) {
	certificate, err := loadCertificate(certPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load X509 certificate: %w", err)
	}

	return identity.NewX509Identity(mspID, certificate)
}

// newSign creates a function that returns a signature that allows the gateway to authenticate the gateway client message.
func newSign(keyPath string) (identity.Sign, error) {
	files, err := os.ReadDir(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key directory: %w", err)
	}
	privateKeyPath := path.Join(keyPath, files[0].Name())
	privateKey, err := loadPrivateKey(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load private key: %w", err)
	}

	sign, err := identity.NewPrivateKeySign(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create signer: %w", err)
	}
	return sign, nil
}

func loadCertificate(filename string) (*x509.Certificate, error) {
	certificatePEM, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read certificate file: %w", err)
	}
	return identity.CertificateFromPEM(certificatePEM)
}

func loadPrivateKey(filename string) (any, error) {
	privateKeyPEM, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key file: %w", err)
	}
	return identity.PrivateKeyFromPEM(privateKeyPEM)
}

