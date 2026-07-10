package siteverification

import (
	"context"

	"connectrpc.com/connect"

	sitev1 "github.com/Westar35/dns-check-service/gen/site_verification/v1"

	verifydomainapp "github.com/Westar35/dns-check-service/internal/app/command/verify_domain"
	deletedomainapp "github.com/Westar35/dns-check-service/internal/app/command/delete_domain_verification"
	getrecordapp "github.com/Westar35/dns-check-service/internal/app/query/get_domain_verification_record"
	getstatusapp "github.com/Westar35/dns-check-service/internal/app/query/get_domain_status"
	listverifiedapp "github.com/Westar35/dns-check-service/internal/app/query/list_verified_domains"

	verifydomainrpc "github.com/Westar35/dns-check-service/internal/api/connectrpc/service/site-verification/rpc/verify_domain"
	deletedomainrpc "github.com/Westar35/dns-check-service/internal/api/connectrpc/service/site-verification/rpc/delete_domain_verification"
	getrecordrpc "github.com/Westar35/dns-check-service/internal/api/connectrpc/service/site-verification/rpc/get_domain_verification_record"
	getstatusrpc "github.com/Westar35/dns-check-service/internal/api/connectrpc/service/site-verification/rpc/get_domain_status"
	listverifiedrpc "github.com/Westar35/dns-check-service/internal/api/connectrpc/service/site-verification/rpc/list_verified_domains"
)

type Service struct {
	verify       *verifydomainapp.Handler
	delete       *deletedomainapp.Handler
	getRecord    *getrecordapp.Handler
	getStatus    *getstatusapp.Handler
	listVerified *listverifiedapp.Handler
}

func NewService(
	verify *verifydomainapp.Handler,
	del *deletedomainapp.Handler,
	getRecord *getrecordapp.Handler,
	getStatus *getstatusapp.Handler,
	listVerified *listverifiedapp.Handler,
) *Service {
	return &Service{verify: verify, delete: del, getRecord: getRecord, getStatus: getStatus, listVerified: listVerified}
}

func (s *Service) VerifyDomain(ctx context.Context, req *connect.Request[sitev1.VerifyDomainRequest]) (*connect.Response[sitev1.VerifyDomainResponse], error) {
	return verifydomainrpc.Handle(ctx, s.verify, req)
}

func (s *Service) DeleteDomainVerification(ctx context.Context, req *connect.Request[sitev1.DeleteDomainVerificationRequest]) (*connect.Response[sitev1.DeleteDomainVerificationResponse], error) {
	return deletedomainrpc.Handle(ctx, s.delete, req)
}

func (s *Service) GetDomainVerificationRecord(ctx context.Context, req *connect.Request[sitev1.GetDomainVerificationRecordRequest]) (*connect.Response[sitev1.GetDomainVerificationRecordResponse], error) {
	return getrecordrpc.Handle(ctx, s.getRecord, req)
}

func (s *Service) GetDomainStatus(ctx context.Context, req *connect.Request[sitev1.GetDomainStatusRequest]) (*connect.Response[sitev1.GetDomainStatusResponse], error) {
	return getstatusrpc.Handle(ctx, s.getStatus, req)
}

func (s *Service) ListVerifiedDomains(ctx context.Context, req *connect.Request[sitev1.ListVerifiedDomainsRequest]) (*connect.Response[sitev1.ListVerifiedDomainsResponse], error) {
	return listverifiedrpc.Handle(ctx, s.listVerified, req)
}