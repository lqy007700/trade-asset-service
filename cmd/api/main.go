package main

import (
	"log"
	"net/http"
	"os"

	"bybit/internal/app/service"
	"bybit/internal/infra/persistence/memory"
	riskstub "bybit/internal/infra/risk"
	walletstub "bybit/internal/infra/wallet"
	httpapi "bybit/internal/transport/http"
)

func main() {
	// 第一版先用内存仓储把业务主链路跑通，后续再替换成 MySQL / Redis / MQ。
	store := memory.NewStore()
	risk := riskstub.NewStaticService()
	wallet := walletstub.NewNoopService()
	assetService := service.NewAssetService(store, risk, wallet)
	server := httpapi.NewServer(assetService)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("asset service listening on %s", addr)
	if err := http.ListenAndServe(addr, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
