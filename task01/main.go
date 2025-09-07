package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"log"
	"math/big"
)

func SelectBlock() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/abc1efc03add4d31965d4d0c65245326")
	if err != nil {
		log.Fatal(err)
	}
	//指定区块
	blockNumber := big.NewInt(5671744)
	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(block.Number().Uint64())     // 区块号
	fmt.Println(block.Time())                // 时间戳
	fmt.Println(block.Difficulty().Uint64()) // 区块难度
	fmt.Println(block.Hash().Hex())          // 区块哈希
	fmt.Println(len(block.Transactions()))   // 交易数量
	count, err := client.TransactionCount(context.Background(), block.Hash())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(count) // 交易数量

}

func EthTransaction() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/abc1efc03add4d31965d4d0c65245326")
	if err != nil {
		log.Fatal(err)
	}
	privateKey, err := crypto.HexToECDSA("5dfd1a368a3044bdf14e89d44a29ff9f3f5e96dc3babed6c49194df897ecb5cd")
	if err != nil {
		log.Fatal(err)
	}
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("error casting public key to ECDSA")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	value := big.NewInt(800000000000000000) // in wei (1 eth)
	//gasLimit := uint64(21000)               // in units
	//gasPrice, err := client.SuggestGasPrice(context.Background())
	//
	toAddress := common.HexToAddress("0x8Eb3757090317138143958586dc0F0D473cfa969")
	//var data []byte
	//tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, data)
	//
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	//signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	//if err != nil {
	//	log.Fatal(err)
	//}
	//err = client.SendTransaction(context.Background(), signedTx)
	//if err != nil {
	//	log.Fatal(err)
	//}
	//fmt.Printf("signedTx: %s", signedTx.Hash().Hex())

	// 1 用 EIP-1559 费用
	tipCap, err := client.SuggestGasTipCap(context.Background()) // maxPriorityFeePerGas
	if err != nil {
		log.Fatal(err)
	}
	head, err := client.HeaderByNumber(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	baseFee := head.BaseFee
	// 给 maxFee 留一定冗余（baseFee*2 + tip）
	maxFee := new(big.Int).Add(new(big.Int).Mul(baseFee, big.NewInt(2)), tipCap)

	// 2 估算 gas（特别是给合约转账时）
	msg := ethereum.CallMsg{
		From:  fromAddress,
		To:    &toAddress,
		Value: value, // 0.8 ETH
		Data:  nil,
	}
	gasLimit, err := client.EstimateGas(context.Background(), msg)
	if err != nil {
		// 如果这里失败，多半就是合约不接受原生 ETH（non-payable）或逻辑会 revert
		log.Fatal("EstimateGas failed, likely non-payable or revert:", err)
	}

	// 3 构造动态费交易
	tx := types.NewTx(&types.DynamicFeeTx{
		ChainID:   chainID,
		Nonce:     nonce,
		GasTipCap: tipCap,
		GasFeeCap: maxFee,
		Gas:       gasLimit,
		To:        &toAddress,
		Value:     value,
		Data:      nil,
	})

	// 4 签名并发送
	signedTx, err := types.SignTx(tx, types.NewCancunSigner(chainID), privateKey)
	// 如果你的 go-ethereum 版本较旧，用 NewLondonSigner 或 NewEIP155Signer
	if err != nil {
		log.Fatal(err)
	}

	if err := client.SendTransaction(context.Background(), signedTx); err != nil {
		log.Fatal(err) // 注意这里的错误信息，很多时候能直说原因
	}
	fmt.Println("hash:", signedTx.Hash().Hex())

}

func check() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/abc1efc03add4d31965d4d0c65245326")
	if err != nil {
		log.Fatal(err)
	}
	// 放在发送交易后
	h := common.HexToHash("")

	// 1) 用节点查交易是否进了内存池/链上
	tx, isPending, err := client.TransactionByHash(context.Background(), h)
	fmt.Println("get tx:", err, "pending?", isPending, "tx!=nil?", tx != nil)

	// 2) 查回执（若还未上链会返回 not found）
	rcpt, err := client.TransactionReceipt(context.Background(), h)
	fmt.Println("receipt:", err)
	if rcpt != nil {
		fmt.Printf("status=%d block=%v gasUsed=%d\n", rcpt.Status, rcpt.BlockNumber, rcpt.GasUsed)
		// status=1 成功；status=0 执行失败（比如给合约转ETH但gas不足/被revert）
	}

}

func check1() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/abc1efc03add4d31965d4d0c65245326")
	if err != nil {
		log.Fatal(err)
	}
	// 1) 取原交易 & 回执
	txHash := common.HexToHash("0x5b72f6e6eeff3924901b77f845db494db46bb919e86a5890701263e78f0ad9ea")
	tx, _, _ := client.TransactionByHash(context.Background(), txHash)
	rcpt, _ := client.TransactionReceipt(context.Background(), txHash)

	// 2) 还原 from，用正确 signer
	chainID, _ := client.NetworkID(context.Background())
	signer := types.LatestSignerForChainID(chainID)
	from, _ := types.Sender(signer, tx)

	// 3) 用较“宽松”的 gas 做 eth_call（防止因为 gas 太小导致模拟也直接 OOG）
	to := tx.To()
	msg := ethereum.CallMsg{
		From: from,
		To:   to,
		Gas:  2_000_000, // 给足，避免模拟时再 OOG
		// EIP-1559 不要求在 CallMsg 里指定费率
		Value: tx.Value(),
		Data:  tx.Data(),
	}

	// 用交易打包时的区块状态来模拟（更还原现场）
	out, err := client.CallContract(context.Background(), msg, rcpt.BlockNumber)
	fmt.Printf("call out len=%d, err=%v\n", len(out), err)

	// 如果有 revert reason，err 通常形如 "execution reverted: <Reason>"
	if err != nil {
		if ce, ok := err.(interface{ Error() string }); ok {
			fmt.Println("revert:", ce.Error())
		}
	}

}

func main() {
	//查询区块
	//SelectBlock()
	//eth转账
	//EthTransaction()
	//check()
	//check1()
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/abc1efc03add4d31965d4d0c65245326")
	if err != nil {
		log.Fatal(err)
	}
	toAddress := common.HexToAddress("0x8Eb3757090317138143958586dc0F0D473cfa969")
	//code, _ := client.CodeAt(context.Background(), toAddress, nil)
	code, err := client.CodeAt(context.Background(), toAddress, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("code len: %d, hex: %x\n", len(code), code)

}
