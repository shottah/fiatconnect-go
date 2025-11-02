package types

// Session data stored in user sessions
type SessionData struct {
	Account string `json:"account"`
	ChainID int    `json:"chainId"`
}

// Network represents the blockchain network
type Network string

const (
	NetworkAlfajores Network = "Alfajores"
	NetworkMainnet   Network = "Mainnet"
)

// ClientAuthStrategy defines the authentication strategy
type ClientAuthStrategy string

const (
	ClientAuthOptional ClientAuthStrategy = "Optional"
	ClientAuthRequired ClientAuthStrategy = "Required"
)

// FiatAccountSchema defines supported fiat account schemas
type FiatAccountSchema string

const (
	AccountNumberFiatAccountSchema FiatAccountSchema = "AccountNumber"
	MobileMoney FiatAccountSchema = "MobileMoney"
	DuniaWallet FiatAccountSchema = "DuniaWallet"
	IBANNumber  FiatAccountSchema = "IBANNumber"
	IFSCAccount FiatAccountSchema = "IFSCAccount"
	PIXAccount  FiatAccountSchema = "PIXAccount"
)

// KycSchema defines supported KYC schemas
type KycSchema string

const (
	PersonalDataAndDocumentsKycSchema KycSchema = "PersonalDataAndDocuments"
)

// FiatType represents fiat currencies
type FiatType string

const (
	USD FiatType = "USD"
	EUR FiatType = "EUR"
	BRL FiatType = "BRL"
	GBP FiatType = "GBP"
	INR FiatType = "INR"
	NGN FiatType = "NGN"
	PHP FiatType = "PHP"
	KES FiatType = "KES"
	GHS FiatType = "GHS"
	UGX FiatType = "UGX"
	ZAR FiatType = "ZAR"
)

// CryptoType represents cryptocurrencies
type CryptoType string

const (
	CELO CryptoType = "CELO"
	cUSD CryptoType = "cUSD"
	cEUR CryptoType = "cEUR"
	cREAL CryptoType = "cREAL"
	USDC CryptoType = "USDC"
	USDT CryptoType = "USDT"
)

// FiatAccountType defines account types
type FiatAccountType string

const (
	BankAccount   FiatAccountType = "BankAccount"
	MobileMoneyAccount FiatAccountType = "MobileMoney"
	DuniaWalletAccount FiatAccountType = "DuniaWallet"
)

// TransferType defines transfer direction
type TransferType string

const (
	TransferIn  TransferType = "TransferIn"
	TransferOut TransferType = "TransferOut"
)

// TransferStatus represents the status of a transfer
type TransferStatus string

const (
	TransferStatusPending          TransferStatus = "TransferStarted"
	TransferStatusWaitingForUser   TransferStatus = "TransferWaitingForUserAction"
	TransferStatusReadyToExecute   TransferStatus = "TransferReadyForUserToSendCryptoFunds"
	TransferStatusTxProcessing     TransferStatus = "TransferFiatFundsDebited"
	TransferStatusComplete         TransferStatus = "TransferComplete"
	TransferStatusFailed           TransferStatus = "TransferFailed"
)

// KycStatus represents KYC status
type KycStatus string

const (
	KycStatusPending   KycStatus = "KycPending"
	KycStatusApproved  KycStatus = "KycApproved"
	KycStatusDenied    KycStatus = "KycDenied"
	KycStatusExpired   KycStatus = "KycExpired"
)

// Request/Response types

// AuthRequest represents the authentication request
type AuthRequest struct {
	Message   string `json:"message" binding:"required"`
	Signature string `json:"signature" binding:"required"`
}

// ClockResponse represents the server clock response
type ClockResponse struct {
	Time string `json:"time"`
}

// QuoteRequest represents a quote request
type QuoteRequest struct {
	FiatType    FiatType     `json:"fiatType" binding:"required"`
	CryptoType  CryptoType   `json:"cryptoType" binding:"required"`
	FiatAmount  *string      `json:"fiatAmount,omitempty"`
	CryptoAmount *string     `json:"cryptoAmount,omitempty"`
	Address     string       `json:"address" binding:"required"`
	Country     string       `json:"country" binding:"required"`
	Region      *string      `json:"region,omitempty"`
}

// QuoteResponse represents a quote response
type QuoteResponse struct {
	QuoteID    string      `json:"quoteId"`
	FiatType   FiatType    `json:"fiatType"`
	CryptoType CryptoType  `json:"cryptoType"`
	FiatAmount string      `json:"fiatAmount"`
	CryptoAmount string    `json:"cryptoAmount"`
	GuaranteedUntil string `json:"guaranteedUntil"`
	TransferType TransferType `json:"transferType"`
	Fee        *string     `json:"fee,omitempty"`
}

// TransferRequest represents a transfer request
type TransferRequest struct {
	FiatAccountID string `json:"fiatAccountId" binding:"required"`
	QuoteID       string `json:"quoteId" binding:"required"`
}

// TransferResponse represents a transfer response
type TransferResponse struct {
	TransferID     string         `json:"transferId"`
	TransferStatus TransferStatus `json:"transferStatus"`
	TransferAddress *string       `json:"transferAddress,omitempty"`
}

// TransferStatusResponse represents transfer status
type TransferStatusResponse struct {
	TransferID     string         `json:"transferId"`
	TransferStatus TransferStatus `json:"transferStatus"`
	TransferAddress *string       `json:"transferAddress,omitempty"`
	TxHash         *string        `json:"txHash,omitempty"`
}

// KycStatusResponse represents KYC status
type KycStatusResponse struct {
	KycSchema KycSchema `json:"kycSchema"`
	KycStatus KycStatus `json:"kycStatus"`
}

// FiatAccountResponse represents a fiat account response
type FiatAccountResponse struct {
	FiatAccountID     string            `json:"fiatAccountId"`
	AccountName       string            `json:"accountName"`
	InstitutionName   string            `json:"institutionName"`
	FiatAccountType   FiatAccountType   `json:"fiatAccountType"`
	FiatAccountSchema FiatAccountSchema `json:"fiatAccountSchema"`
}
