package delete_domain_verification

import (
	"context"

	"connectrpc.com/connect"

	sitev1 "github.com/Westar35/dns-check-service/gen/site_verification/v1"
	interceptor "github.com/Westar35/dns-check-service/internal/api/connectrpc/interceptor"
	mapper "github.com/Westar35/dns-check-service/internal/api/connectrpc/service/site_verification/mapper"
	deletedomainverification "github.com/Westar35/dns-check-service/internal/app/command/delete_domain_verification"
)

func Handle(
	ctx context.Context,
	h *deletedomainverification.Handler,
	req *connect.Request[sitev1.DeleteDomainVerificationRequest],
) (*connect.Response[sitev1.DeleteDomainVerificationResponse], error) {
	accountID, err := interceptor.AccountIDFromContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	result, err := h.Handle(ctx, deletedomainverification.Command{
		AccountID: accountID,
		Domain:    req.Msg.GetDomain(),
	})
	if err != nil {
		return nil, mapper.MapError(err)
	}

	resp := &sitev1.DeleteDomainVerificationResponse{
		Domain: result.Domain,
		Status: mapper.MapStatus(result.Status),
	}
	return connect.NewResponse(resp), nil
}
