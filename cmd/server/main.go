package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"presignedservice/internal/config"
	"presignedservice/internal/http/handlers"
	"presignedservice/internal/http/router"
	mongorepo "presignedservice/internal/repository/mongo"
	"presignedservice/internal/service/upload"
	miniostore "presignedservice/internal/storage/minio"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	minioClient, err := miniostore.New(
		cfg.MinioEndpoint,
		cfg.MinioAccessKey,
		cfg.MinioSecretKey,
		cfg.MinioUseSSL,
	)
	if err != nil {
		log.Fatalf("init minio: %v", err)
	}

	mongoClient, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		log.Fatalf("connect mongo: %v", err)
	}
	defer func() {
		_ = mongoClient.Disconnect(context.Background())
	}()

	if err := mongoClient.Ping(ctx, nil); err != nil {
		log.Fatalf("ping mongo: %v", err)
	}

	repo, err := mongorepo.NewUploadedFileRepository(ctx, mongoClient.Database(cfg.MongoDatabase))
	if err != nil {
		log.Fatalf("init repository: %v", err)
	}

	uploadSvc := upload.NewService(upload.Dependencies{
		Bucket:        cfg.MinioBucket,
		Expire:        cfg.PresignedExpireDuration,
		AllowedTypes:  cfg.AllowedContentTypes,
		Storage:       minioClient,
		UploadedFiles: repo,
		Now:           time.Now,
	})
	h := handlers.NewUploadHandler(uploadSvc)

	httpHandler := router.New(router.Dependencies{
		UploadHandler: h,
		UseFakeJWT:    cfg.JWTMode == "fake",
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server stopped: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	<-stop

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
