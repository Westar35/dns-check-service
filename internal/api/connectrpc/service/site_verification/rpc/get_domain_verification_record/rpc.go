package get_domain_verification_record

import (
	"context"

	"connectrpc.com/connect"

	sitev1 "github.com/Westar35/dns-check-service/gen/site_verification/v1"
	interceptor "github.com/Westar35/dns-check-service/internal/api/connectrpc/interceptor"
	mapper "github.com/Westar35/dns-check-service/internal/api/connectrpc/service/site_verification/mapper"
	getdomainverificationrecord "github.com/Westar35/dns-check-service/internal/app/query/get_domain_verification_record"
)

func Handle(
	ctx context.Context,
	h *getdomainverificationrecord.Handler,
	req *connect.Request[sitev1.GetDomainVerificationRecordRequest],
) (*connect.Response[sitev1.GetDomainVerificationRecordResponse], error) {
	accountID, err := interceptor.AccountIDFromContext(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	result, err := h.Handle(ctx, getdomainverificationrecord.Query{
		AccountID: accountID,
		Domain:    req.Msg.GetDomain(),
	})
	if err != nil {
		return nil, mapper.MapError(err)
	}

	resp := &sitev1.GetDomainVerificationRecordResponse{
		Domain:           result.Domain,
		RecordType:       result.RecordType,
		RecordName:       result.RecordName,
		RecordValue:      result.RecordValue,
		VerificationHash: result.VerificationHash,
	}
	return connect.NewResponse(resp), nil
}
