package list_verified_domains

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	sitev1 "github.com/Westar35/dns-check-service/gen/site_verification/v1"
	interceptor "github.com/Westar35/dns-check-service/internal/api/connectrpc/interceptor"
	mapper "github.com/Westar35/dns-check-service/internal/api/connectrpc/service/site_verification/mapper"
	listverifieddomains "github.com/Westar35/dns-check-service/internal/app/query/list_verified_domains"
)

func Handle(
	ctx context.Context,
	h *listverifieddomains.Handler,
	req *connect.Request[sitev1.ListVerifiedDomainsRequest],
) (*connect.Response[sitev1.ListVerifiedDomainsResponse], error) {
	accountID, err := interceptor.AccountIDFromContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	result, err := h.Handle(ctx, listverifieddomains.Query{
		AccountID: accountID,
	})
	if err != nil {
		return nil, mapper.MapError(err)
	}

	items := make([]*sitev1.VerifiedDomainItem, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, &sitev1.VerifiedDomainItem{
			Domain:     item.Domain,
			Status:     mapper.MapStatus(item.Status),
			VerifiedAt: timestamppb.New(item.VerifiedAt),
			CreatedAt:  timestamppb.New(item.CreatedAt),
			UpdatedAt:  timestamppb.New(item.UpdatedAt),
		})
	}

	return connect.NewResponse(&sitev1.ListVerifiedDomainsResponse{Domains: items}), nil
}
