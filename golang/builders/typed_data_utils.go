package builders

import (
	"fmt"

	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

// convertTypedDataToMap converts apitypes.TypedData to a JSON-serializable map.
func convertTypedDataToMap(typedData *apitypes.TypedData) map[string]interface{} {
	typesMap := make(map[string]interface{})
	for typeName, typeFields := range typedData.Types {
		fields := make([]map[string]string, len(typeFields))
		for i, field := range typeFields {
			fields[i] = map[string]string{
				"name": field.Name,
				"type": field.Type,
			}
		}
		typesMap[typeName] = fields
	}

	domainMap := make(map[string]interface{})
	if typedData.Domain.Name != "" {
		domainMap["name"] = typedData.Domain.Name
	}
	if typedData.Domain.Version != "" {
		domainMap["version"] = typedData.Domain.Version
	}
	if typedData.Domain.ChainId != nil {
		domainMap["chainId"] = fmt.Sprintf("%v", typedData.Domain.ChainId)
	}
	if typedData.Domain.VerifyingContract != "" {
		domainMap["verifyingContract"] = typedData.Domain.VerifyingContract
	}

	return map[string]interface{}{
		"types":       typesMap,
		"primaryType": typedData.PrimaryType,
		"domain":      domainMap,
		"message":     typedData.Message,
	}
}
