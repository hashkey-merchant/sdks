package builders

import (
	"crypto"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

var signingMethodES256K = &jwtlib.SigningMethodECDSA{
	Name:      "ES256K",
	Hash:      crypto.SHA256,
	KeySize:   32,
	CurveBits: 256,
}

func init() {
	jwtlib.RegisterSigningMethod(signingMethodES256K.Alg(), func() jwtlib.SigningMethod {
		return signingMethodES256K
	})
}
