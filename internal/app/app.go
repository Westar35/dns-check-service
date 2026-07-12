package app

import (
	"context"
	"net/http"

	"connectrpc.com/connect"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	sitev1connect "github.com/Westar35/dns-check-service/gen/site_verification/v1/sitev1connect"

	config "github.com/Westar35/dns-check-service/internal/config"

	interceptor "github.com/Westar35/dns-check-service/internal/api/connectrpc/interceptor"
	siteverification "github.com/Westar35/dns-check-service/internal/api/connectrpc/service/site_verification"

	deletedomainapp "github.com/Westar35/dns-check-service/internal/app/command/delete_domain_verification"
	verifydomainapp "github.com/Westar35/dns-check-service/internal/app/command/verify_domain"
	getstatusapp "github.com/Westar35/dns-check-service/internal/app/query/get_domain_status"
	getrecordapp "github.com/Westar35/dns-check-service/internal/app/query/get_domain_verification_record"
	listverifiedapp "github.com/Westar35/dns-check-service/internal/app/query/list_verified_domains"
	domainverification "github.com/Westar35/dns-check-service/internal/app/service/domain_verification"

	mongodb "github.com/Westar35/dns-check-service/internal/infra/repository/aggregate/domain/mongodb"
	dns "github.com/Westar35/dns-check-service/internal/pkg/dns"
)

type App struct {
	httpServer *http.Server
}

func New(ctx context.Context, cfg config.Config) (*App, error) {
	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		return nil, err
	}
	collection := mongoClient.Database(cfg.MongoDatabase).Collection(cfg.MongoCollection)

	repo := mongodb.New(collection)
	if err := repo.EnsureIndexes(ctx); err != nil {
		return nil, err
	}

	resolver := dns.New(cfg.DNSServers, cfg.DNSTimeout)
	verification := domainverification.New(resolver)

	verifyHandler := verifydomainapp.NewHandler(repo, verification)
	deleteHandler := deletedomainapp.NewHandler(repo)
	recordHandler := getrecordapp.NewHandler(verification)
	statusHandler := getstatusapp.NewHandler(repo)
	listHandler := listverifiedapp.NewHandler(repo)

	svc := siteverification.NewService(verifyHandler, deleteHandler, recordHandler, statusHandler, listHandler)

	mux := http.NewServeMux()
	path, handler := sitev1connect.NewSiteVerificationServiceHandler(svc, connect.WithInterceptors(interceptor.AccountID()))
	mux.Handle(path, handler)

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	return &App{httpServer: &http.Server{Addr: cfg.HTTPAddr, Handler: mux}}, nil
}

func (a *App) Run() error { return a.httpServer.ListenAndServe() }
