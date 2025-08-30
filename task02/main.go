package main

import (
	counter "GolandProjects/dapp-actual-project/task02/contracts"
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"log"
	"math/big"
	"os"
	"time"
)

func mustHexToECDSA(hexKey string) *ecdsa.PrivateKey {
	pk, err := crypto.HexToECDSA(hexKey)
	if err != nil {
		log.Fatalf("invalid private key: %v", err)
	}
	return pk
}

func Deploy() {
	// 1) 连接 Sepolia
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/abc1efc03add4d31965d4d0c65245326")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// 2) 读取私钥（优先用环境变量，避免硬编码；留了 fallback 兼容你现在的用法）
	privHex := os.Getenv("PRIVATE_KEY")
	if privHex == "" {
		privHex = ""
	}
	privateKey := mustHexToECDSA(privHex)

	// 3) 推导地址 & 基本信息
	pub := privateKey.Public()
	pubECDSA, ok := pub.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("public key type assertion failed")
	}
	from := crypto.PubkeyToAddress(*pubECDSA)

	// 打印地址与余额，便于排查
	bal, _ := client.BalanceAt(context.Background(), from, nil)
	fmt.Println("From:", from.Hex())
	fmt.Println("Balance(wei):", bal.String())

	// 4) 获取 nonce / chainID
	nonce, err := client.PendingNonceAt(context.Background(), from)
	if err != nil {
		log.Fatal(err)
	}
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// 5) 使用 EIP-1559 费用（建议小费 + 动态 fee cap）
	tip, err := client.SuggestGasTipCap(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	hdr, err := client.HeaderByNumber(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	base := hdr.BaseFee
	// 常用经验：maxFee = base*2 + tip（给涨价留余量）
	maxFee := new(big.Int).Add(new(big.Int).Mul(base, big.NewInt(2)), tip)

	// 6) 组合 TransactOpts（GasLimit 设 0 让后端自动估算）
	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0) // 部署不转 ETH
	auth.GasLimit = 0          // 0 = 交给后端估算
	auth.GasTipCap = tip       // maxPriorityFeePerGas
	auth.GasFeeCap = maxFee    // maxFeePerGas
	auth.GasPrice = nil        // 不使用老的 GasPrice 字段

	// 7) 部署合约（无构造参数的 Counter）
	contractAddr, tx, instance, err := counter.DeployCounter(auth, client)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Deploy TX:", tx.Hash().Hex())
	fmt.Println("Pending contract address (predicted):", contractAddr.Hex())

	// 8) 等待上链（带超时），并打印回执详情
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	receipt, err := bind.WaitMined(ctx, client, tx)
	if err != nil {
		log.Fatalf("wait mined err: %v", err)
	}
	if receipt == nil {
		log.Fatal("receipt is nil (tx may not be broadcast)")
	}

	fmt.Println("======== Receipt ========")
	fmt.Println("TxHash:", receipt.TxHash.Hex())
	if receipt.BlockNumber != nil {
		fmt.Println("BlockNumber:", receipt.BlockNumber.Uint64())
	}
	fmt.Println("Status:", receipt.Status) // 1=成功, 0=失败
	fmt.Println("GasUsed:", receipt.GasUsed)
	fmt.Println("ContractAddress:", receipt.ContractAddress.Hex())

	// 9) 打印交易构造详情（便于排查）
	txData := tx.Data()
	fmt.Println("InputData(len):", len(txData))
	fmt.Println("InputData(hex_prefix):", hex.EncodeToString(txData[:min(16, len(txData))]), "...")

	_ = instance // 后续可用 instance 继续读写合约
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func ExecContract() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/abc1efc03add4d31965d4d0c65245326")
	if err != nil {
		log.Fatal(err)
	}
	counterContract, err := counter.NewCounter(common.HexToAddress("0x9Cf003837C1A384AFdAa28F265696931eC339640"), client)
	if err != nil {
		log.Fatal(err)
	}

	privateKey, err := crypto.HexToECDSA("")
	if err != nil {
		log.Fatal(err)
	}

	opt, err := bind.NewKeyedTransactorWithChainID(privateKey, big.NewInt(11155111))
	if err != nil {
		log.Fatal(err)
	}
	tx, err := counterContract.Increment(opt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("tx hash:", tx.Hash().Hex())

	callOpt := &bind.CallOpts{Context: context.Background()}
	valueInContract, err := counterContract.GetCount(callOpt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("value:", valueInContract)
}

func main() {
	//部署合约
	//Deploy()
	ExecContract()
}
