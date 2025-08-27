package main

import (
	"ewallet-ledger/internal/ledger"
	"ewallet-ledger/internal/transaction"
	"log"
	"net"
	"strconv"

	"github.com/gin-gonic/gin"

	pb "ewallet-ledger/ewallet-ledger/proto"
	"ewallet-ledger/internal/user"
	"ewallet-ledger/internal/wallet"
	"ewallet-ledger/pkg/Conf"
	"ewallet-ledger/pkg/auth"
	"ewallet-ledger/pkg/db"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "ewallet-ledger/docs" // generated docs

	"google.golang.org/grpc"
)

func main() {

	conf, err := Conf.LoadConfig()
	if err != nil {
		log.Fatal("cannot load config:", err)
	}

	db.Connect(conf.Database.URL)
	defer db.CloseDB() // pastikan ditutup saat exit

	txRepo := transaction.NewRepository(db.Pool)
	transactionService := transaction.NewService(txRepo)

	ledgerRepo := ledger.NewRepository(db.Pool)
	ledgerService := ledger.NewService(ledgerRepo)

	walletRepo := wallet.NewRepository(db.Pool)
	walletService := wallet.NewService(walletRepo, transactionService, ledgerService)

	walletHandler := wallet.NewHandler(walletService)

	userRepo := user.NewRepository(db.Pool)
	userService := user.NewService(userRepo, walletService)

	jwtManager := auth.NewJWTManager(conf.JWT.Secret, conf.JWT.TTL)
	userHandler := user.NewHandler(userService, jwtManager)

	go func() {
		r := gin.Default()
		user.RegisterRoutes(r, userHandler)
		wallet.RegisterRoutes(r, walletHandler, jwtManager)
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

		log.Printf("HTTP server running at :%d", conf.Server.Port)
		if err := r.Run(":" + strconv.Itoa(conf.Server.Port)); err != nil {
			log.Fatal("failed to run HTTP server:", err)
		}
	}()

	go func() {
		lis, err := net.Listen("tcp", ":"+strconv.Itoa(conf.Server.Grpc))
		if err != nil {
			log.Fatal("failed to listen:", err)
		}

		grpcServer := grpc.NewServer()
		pb.RegisterUserServiceServer(grpcServer, &user.UserGRPCServer{
			Service:       userService,
			JWT:           jwtManager,
			WalletService: walletService,
		})
		pb.RegisterWalletServiceServer(grpcServer, &wallet.WalletGRPCServer{
			Service: walletService,
		})

		log.Println("gRPC server running at ::" + strconv.Itoa(conf.Server.Grpc))
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatal("failed to serve gRPC:", err)
		}
	}()

	// Block main thread
	select {}
}
