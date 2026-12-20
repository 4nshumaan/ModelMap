package detection

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"time"
)

// signV4 adds AWS Signature Version 4 headers to a request, so it can be
// sent to an S3-compatible service (like MinIO) with the given keys.
// It supports requests with an empty body, which is all the scanner needs.
//
// The steps follow the AWS "Signature Version 4" specification.
func signV4(req *http.Request, accessKey, secretKey, region string) {
	const service = "s3"
	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z") // e.g. 20260101T120000Z
	dateStamp := now.Format("20060102")       // e.g. 20260101

	emptyBodyHash := sha256Hex("")
	host := req.URL.Host

	req.Header.Set("Host", host)
	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("x-amz-content-sha256", emptyBodyHash)

	// 1. Canonical request.
	canonicalURI := req.URL.EscapedPath()
	if canonicalURI == "" {
		canonicalURI = "/"
	}
	canonicalQuery := req.URL.Query().Encode() // sorted key=value&...
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalHeaders := "host:" + host + "\n" +
		"x-amz-content-sha256:" + emptyBodyHash + "\n" +
		"x-amz-date:" + amzDate + "\n"
	canonicalRequest := req.Method + "\n" +
		canonicalURI + "\n" +
		canonicalQuery + "\n" +
		canonicalHeaders + "\n" +
		signedHeaders + "\n" +
		emptyBodyHash

	// 2. String to sign.
	scope := dateStamp + "/" + region + "/" + service + "/aws4_request"
	stringToSign := "AWS4-HMAC-SHA256\n" +
		amzDate + "\n" +
		scope + "\n" +
		sha256Hex(canonicalRequest)

	// 3. Signing key (a chain of HMACs) and the final signature.
	kDate := hmacSHA256([]byte("AWS4"+secretKey), dateStamp)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, service)
	kSigning := hmacSHA256(kService, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))

	// 4. Authorization header.
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 "+
		"Credential="+accessKey+"/"+scope+", "+
		"SignedHeaders="+signedHeaders+", "+
		"Signature="+signature)
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func hmacSHA256(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}
