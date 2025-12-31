package xgrpc

import (
	"github.com/golang/protobuf/ptypes/any"
	spb "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var OK = &spb.Status{
	Code:    int32(codes.OK),
	Message: "OK",
	Details: make([]*any.Any, 0),
}

// ExtractCodes cause from error to ecode.
func ExtractCodes(e error) *spb.Status {
	if e == nil {
		return OK
	}
	// todo: we don't want to do code type conversion, so we use grpc standard code for processing
	// if there is a standard grpc error, return the custom ecode encoding directly
	gst, _ := status.FromError(e)
	return &spb.Status{
		Code:    int32(gst.Code()),
		Message: gst.Message(),
		Details: make([]*any.Any, 0),
	}
}
