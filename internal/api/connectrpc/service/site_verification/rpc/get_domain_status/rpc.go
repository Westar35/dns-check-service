package get_domain_status

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	sitev1 "github.com/Westar35/dns-check-service/gen/site_verification/v1"
	interceptor "github.com/Westar35/dns-check-service/internal/api/connectrpc/interceptor"
	mapper "github.com/Westar35/dns-check-service/internal/api/connectrpc/service/site_verification/mapper"
	getdomainstatus "github.com/Westar35/dns-check-service/internal/app/query/get_domain_status"
)

func Handle(
	ctx context.Context,
	h *getdomainstatus.Handler,
	req *connect.Request[sitev1.GetDomainStatusRequest],
) (*connect.Response[sitev1.GetDomainStatusResponse], error) {
	accountID, err := interceptor.AccountIDFromContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	result, err := h.Handle(ctx, getdomainstatus.Query{
		AccountID: accountID,
		Domain:    req.Msg.GetDomain(),
	})
	if err != nil {
		return nil, mapper.MapError(err)
	}

	resp := &sitev1.GetDomainStatusResponse{
		Domain: result.Domain,
		Status: mapper.MapStatus(result.Status),
	}
	if result.VerifiedAt != nil {
		resp.VerifiedAt = timestamppb.New(*result.VerifiedAt)
	}
	return connect.NewResponse(resp), nil
}
