package mongodb

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	domainaggregate "github.com/Westar35/dns-check-service/internal/domain/aggregate/domain"
	accountID "github.com/Westar35/dns-check-service/internal/domain/model/account_id"
	normalizeddomainname "github.com/Westar35/dns-check-service/internal/domain/model/normalized_domain_name"
)

type Repository struct {
	collection *mongo.Collection
}

func New(collection *mongo.Collection) *Repository { return &Repository{collection: collection} }

func (r *Repository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.M{"domain": 1},
		Options: options.Index().SetUnique(true),
	})
	return err
}

func (r *Repository) FindByDomain(
	ctx context.Context,
	domain normalizeddomainname.NormalizedDomainName,
) (domainaggregate.Domain, error) {
	var dto domainDTO
	err := r.collection.FindOne(ctx, bson.M{"domain": domain.String()}).Decode(&dto)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return domainaggregate.Domain{}, domainaggregate.ErrNotFound
	}
	if err != nil {
		return domainaggregate.Domain{}, err
	}
	return fromDTO(dto)
}

func (r *Repository) Save(ctx context.Context, domain domainaggregate.Domain) error {
	dto := toDTO(domain)
	_, err := r.collection.ReplaceOne(
		ctx,
		bson.M{"domain": dto.Domain},
		dto,
		options.Replace().SetUpsert(true),
	)
	return err
}

func (r *Repository) Delete(ctx context.Context, domain normalizeddomainname.NormalizedDomainName) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"domain": domain.String()})
	return err
}

func (r *Repository) ListByAccount(
	ctx context.Context,
	accountID accountID.AccountID,
) ([]domainaggregate.Domain, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"verified_users.account_id": accountID.String()})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	result := make([]domainaggregate.Domain, 0)
	for cursor.Next(ctx) {
		var dto domainDTO
		if err := cursor.Decode(&dto); err != nil {
			return nil, err
		}
		domain, err := fromDTO(dto)
		if err != nil {
			return nil, err
		}
		result = append(result, domain)
	}
	return result, cursor.Err()
}
