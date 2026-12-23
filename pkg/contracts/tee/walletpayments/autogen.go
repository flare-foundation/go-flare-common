// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package walletpayments

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// FeeScheduleEntry is an auto generated low-level Go binding around an user-defined struct.
type FeeScheduleEntry struct {
	FactorBIPS   int16
	DelaySeconds uint16
}

// IBtcAccountConfiguredAnchor is an auto generated low-level Go binding around an user-defined struct.
type IBtcAccountConfiguredAnchor struct {
	GenesisTxid [32]byte
	GenesisVout uint32
}

// IBtcAccountConfiguredProof is an auto generated low-level Go binding around an user-defined struct.
type IBtcAccountConfiguredProof struct {
	Signatures   IFdc2VerificationFdc2Signatures
	Header       IFdc2HubFdc2ResponseHeader
	RequestBody  IBtcAccountConfiguredRequestBody
	ResponseBody IBtcAccountConfiguredResponseBody
}

// IBtcAccountConfiguredRequestBody is an auto generated low-level Go binding around an user-defined struct.
type IBtcAccountConfiguredRequestBody struct {
	AccountIndex uint32
	PublicKeys   [][]byte
	Threshold    uint64
	Anchors      []IBtcAccountConfiguredAnchor
}

// IBtcAccountConfiguredResponseBody is an auto generated low-level Go binding around an user-defined struct.
type IBtcAccountConfiguredResponseBody struct {
	Status         uint8
	AccountAddress string
	ChangeAddress  string
}

// IBtcAccountStatesBtcLaneState is an auto generated low-level Go binding around an user-defined struct.
type IBtcAccountStatesBtcLaneState struct {
	Anchor      IBtcAccountsBtcAnchor
	LastSettled ICspInstructionsLaneUse
	Unconfirmed uint64
	Instruction ICspInstructionsInstructionRecord
	Nonce       uint64
	Attempts    []ICspInstructionsAttempt
	Commitments []IBtcAccountsBtcAttemptCommitment
}

// IBtcAccountsBtcAnchor is an auto generated low-level Go binding around an user-defined struct.
type IBtcAccountsBtcAnchor struct {
	GenesisTxid [32]byte
	GenesisVout uint32
	NextNonce   uint64
}

// IBtcAccountsBtcAttemptCommitment is an auto generated low-level Go binding around an user-defined struct.
type IBtcAccountsBtcAttemptCommitment struct {
	Txid           [32]byte
	NextAnchorTxid [32]byte
	NextAnchorVout uint32
}

// IBtcAccountsBtcConfirmedAttemptCommitment is an auto generated low-level Go binding around an user-defined struct.
type IBtcAccountsBtcConfirmedAttemptCommitment struct {
	ConfirmedAttempt uint32
	Txid             [32]byte
}

// IBtcAccountsBtcProposalCommitment is an auto generated low-level Go binding around an user-defined struct.
type IBtcAccountsBtcProposalCommitment struct {
	AnchorIndex    uint32
	Nonce          uint64
	NextAnchorVout uint32
	Txid           [32]byte
	NextAnchorTxid [32]byte
}

// IBtcBlockReferenceProof is an auto generated low-level Go binding around an user-defined struct.
type IBtcBlockReferenceProof struct {
	Signatures   IFdc2VerificationFdc2Signatures
	Header       IFdc2HubFdc2ResponseHeader
	RequestBody  IBtcBlockReferenceRequestBody
	ResponseBody IBtcBlockReferenceResponseBody
}

// IBtcBlockReferenceRequestBody is an auto generated low-level Go binding around an user-defined struct.
type IBtcBlockReferenceRequestBody struct {
	BlockHash [32]byte
}

// IBtcBlockReferenceResponseBody is an auto generated low-level Go binding around an user-defined struct.
type IBtcBlockReferenceResponseBody struct {
	Height         uint32
	MedianTimePast uint64
	RateSatPerKvB  uint64
}

// IBtcEscrowsBtcEscrowTerms is an auto generated low-level Go binding around an user-defined struct.
type IBtcEscrowsBtcEscrowTerms struct {
	PreimageHash [32]byte
	Amount       uint64
	ExpiresAt    uint64
	Counterparty []byte
}

// IBtcParamsBtcBlockReference is an auto generated low-level Go binding around an user-defined struct.
type IBtcParamsBtcBlockReference struct {
	BlockHash      [32]byte
	Height         uint32
	MedianTimePast uint64
	RateSatPerKvB  uint64
}

// IBtcParamsBtcConsensusParams is an auto generated low-level Go binding around an user-defined struct.
type IBtcParamsBtcConsensusParams struct {
	RuleVersion                uint8
	MinPaymentAmountSat        uint32
	DustRelayFeeSatPerKvB      uint16
	BatchDeadlineSeconds       uint16
	MaxOutputsPerPayment       uint8
	MaxChangeOutputs           uint8
	ScoreFreeChangeOutputs     uint8
	MaxSweptInputs             uint8
	MinFundingConfirmations    uint8
	AnchorSpendDepth           uint8
	FeeReferenceWindowBlocks   uint8
	BlockReferenceMaxAgeBlocks uint8
	FeeReferenceFloorSatPerKvB uint32
	FeeTargetBIPS              uint16
	FeeEstimateTargetBlocks    uint8
	FeeRateMinBIPS             uint16
	FeeRateMaxBIPS             uint16
	FeeCeilingSatPerKvB        uint32
}

// IBtcParamsBtcWalletParams is an auto generated low-level Go binding around an user-defined struct.
type IBtcParamsBtcWalletParams struct {
	BatchDeadlineSeconds    uint16
	MaxOutputsPerPayment    uint8
	MaxChangeOutputs        uint8
	ScoreFreeChangeOutputs  uint8
	MaxSweptInputs          uint8
	MinFundingConfirmations uint8
	AnchorSpendDepth        uint8
	FeeCeilingSatPerKvB     uint32
}

// ICspInstructionsAttempt is an auto generated low-level Go binding around an user-defined struct.
type ICspInstructionsAttempt struct {
	PackageHash         [32]byte
	ChainCommitmentHash [32]byte
	Proposer            common.Address
	SettledAt           uint64
	Fee                 *big.Int
}

// ICspInstructionsEligible is an auto generated low-level Go binding around an user-defined struct.
type ICspInstructionsEligible struct {
	SequencePosition uint64
	Attempt          uint32
	Generation       uint64
}

// ICspInstructionsInstructionRecord is an auto generated low-level Go binding around an user-defined struct.
type ICspInstructionsInstructionRecord struct {
	Kind                      uint8
	Lane                      uint32
	EmittedAt                 uint64
	FromPaymentId             uint64
	ToPaymentId               uint64
	Settled                   bool
	Nullified                 bool
	NullifiedBeforeSettlement bool
}

// ICspInstructionsLaneUse is an auto generated low-level Go binding around an user-defined struct.
type ICspInstructionsLaneUse struct {
	Used             bool
	SequencePosition uint64
}

// ICspInstructionsPendingReset is an auto generated low-level Go binding around an user-defined struct.
type ICspInstructionsPendingReset struct {
	SequencePosition uint64
	Attempt          uint32
}

// ICspProposalCheckProof is an auto generated low-level Go binding around an user-defined struct.
type ICspProposalCheckProof struct {
	Signatures   IFdc2VerificationFdc2Signatures
	Header       IFdc2HubFdc2ResponseHeader
	RequestBody  ICspProposalCheckRequestBody
	ResponseBody ICspProposalCheckResponseBody
}

// ICspProposalCheckRequestBody is an auto generated low-level Go binding around an user-defined struct.
type ICspProposalCheckRequestBody struct {
	SenderAddress      string
	SequencePosition   uint64
	Attempt            uint32
	EligibleGeneration uint64
	PackageHash        [32]byte
}

// ICspProposalCheckResponseBody is an auto generated low-level Go binding around an user-defined struct.
type ICspProposalCheckResponseBody struct {
	ProposerAddress     common.Address
	Score               *big.Int
	PaymentCount        uint32
	ChainCommitmentHash [32]byte
	EnvelopeHash        [32]byte
	RequestBlockNumber  uint64
	Fee                 *big.Int
}

// ICspProposalsCspSourceSettings is an auto generated low-level Go binding around an user-defined struct.
type ICspProposalsCspSourceSettings struct {
	FinalizationGraceSeconds uint16
	ProposerRedundancy       uint8
	ProposerFeeWei           *big.Int
}

// ICspProposalsLeader is an auto generated low-level Go binding around an user-defined struct.
type ICspProposalsLeader struct {
	SequencePosition     uint64
	Attempt              uint32
	Lane                 uint32
	GraceEndsAt          uint64
	PaymentCount         uint32
	BlockReferenceHeight uint32
	PackageHash          [32]byte
	ChainCommitmentHash  [32]byte
	Proposer             common.Address
	RequestBlockNumber   uint64
	Fee                  *big.Int
	Score                *big.Int
}

// ICspQueueQueuedPayment is an auto generated low-level Go binding around an user-defined struct.
type ICspQueueQueuedPayment struct {
	RecipientAddress string
	TokenId          []byte
	Amount           *big.Int
	PaymentReference [32]byte
}

// ICspQueueSettledBatch is an auto generated low-level Go binding around an user-defined struct.
type ICspQueueSettledBatch struct {
	FromPaymentId    uint64
	ToPaymentId      uint64
	SequencePosition uint64
}

// IDiamondFacetCut is an auto generated low-level Go binding around an user-defined struct.
type IDiamondFacetCut struct {
	FacetAddress      common.Address
	Action            uint8
	FunctionSelectors [][4]byte
}

// IDiamondLoupeFacet is an auto generated low-level Go binding around an user-defined struct.
type IDiamondLoupeFacet struct {
	FacetAddress      common.Address
	FunctionSelectors [][4]byte
}

// IEscrowsEscrowTerms is an auto generated low-level Go binding around an user-defined struct.
type IEscrowsEscrowTerms struct {
	PreimageHash [32]byte
	Amount       *big.Int
	ExpiresAt    uint64
	TokenId      []byte
}

// IFdc2HubFdc2ResponseHeader is an auto generated low-level Go binding around an user-defined struct.
type IFdc2HubFdc2ResponseHeader struct {
	AttestationType    [32]byte
	SourceId           [32]byte
	ThresholdBIPS      uint16
	ProofOwner         common.Address
	Cosigners          []common.Address
	CosignersThreshold uint64
	Timestamp          uint64
}

// IFdc2ProofPolicyProofPolicy is an auto generated low-level Go binding around an user-defined struct.
type IFdc2ProofPolicyProofPolicy struct {
	RequiredTeeSignatures uint16
	ThresholdBIPS         uint16
}

// IFdc2VerificationFdc2Signatures is an auto generated low-level Go binding around an user-defined struct.
type IFdc2VerificationFdc2Signatures struct {
	SigningPolicySignatures []byte
	TeeSignatures           []Signature
	CosignerSignatures      []Signature
}

// IFeeSchedulesFeeScheduleLimits is an auto generated low-level Go binding around an user-defined struct.
type IFeeSchedulesFeeScheduleLimits struct {
	MaxEntries      uint8
	MaxDelaySeconds uint16
}

// IFeeSchedulesFeeScheduleLimitsInput is an auto generated low-level Go binding around an user-defined struct.
type IFeeSchedulesFeeScheduleLimitsInput struct {
	MaxDelaySeconds uint16
	MaxEntries      uint8
	SourceId        [32]byte
}

// INativeNonceAccountConfiguredProof is an auto generated low-level Go binding around an user-defined struct.
type INativeNonceAccountConfiguredProof struct {
	Signatures   IFdc2VerificationFdc2Signatures
	Header       IFdc2HubFdc2ResponseHeader
	RequestBody  INativeNonceAccountConfiguredRequestBody
	ResponseBody INativeNonceAccountConfiguredResponseBody
}

// INativeNonceAccountConfiguredRequestBody is an auto generated low-level Go binding around an user-defined struct.
type INativeNonceAccountConfiguredRequestBody struct {
	AccountAddress string
	PublicKeys     [][]byte
	Threshold      uint64
}

// INativeNonceAccountConfiguredResponseBody is an auto generated low-level Go binding around an user-defined struct.
type INativeNonceAccountConfiguredResponseBody struct {
	Status   uint8
	Sequence uint64
}

// ISourceConfigSource is an auto generated low-level Go binding around an user-defined struct.
type ISourceConfigSource struct {
	KeyType          [32]byte
	OpType           [32]byte
	PaymentModel     uint8
	ChainKind        uint8
	Registered       bool
	Enabled          bool
	CustodianEscrows bool
	TeeEscrows       bool
}

// ISourceConfigSourceRegistration is an auto generated low-level Go binding around an user-defined struct.
type ISourceConfigSourceRegistration struct {
	SourceId     [32]byte
	KeyType      [32]byte
	OpType       [32]byte
	PaymentModel uint8
	ChainKind    uint8
}

// IWalletSettlementPositionAttempts is an auto generated low-level Go binding around an user-defined struct.
type IWalletSettlementPositionAttempts struct {
	SequencePosition uint64
	AttemptCount     uint32
}

// IWalletSettlementProof is an auto generated low-level Go binding around an user-defined struct.
type IWalletSettlementProof struct {
	Signatures   IFdc2VerificationFdc2Signatures
	Header       IFdc2HubFdc2ResponseHeader
	RequestBody  IWalletSettlementRequestBody
	ResponseBody IWalletSettlementResponseBody
}

// IWalletSettlementRequestBody is an auto generated low-level Go binding around an user-defined struct.
type IWalletSettlementRequestBody struct {
	OpType                [32]byte
	SenderAddress         string
	FirstSequencePosition uint64
	Count                 uint64
}

// IWalletSettlementResponseBody is an auto generated low-level Go binding around an user-defined struct.
type IWalletSettlementResponseBody struct {
	ActualFee             *big.Int
	AuthorisedFee         *big.Int
	MultiAttemptPositions []IWalletSettlementPositionAttempts
}

// IXrpEscrowsXrpEscrowTerms is an auto generated low-level Go binding around an user-defined struct.
type IXrpEscrowsXrpEscrowTerms struct {
	PreimageHash [32]byte
	Amount       *big.Int
	ExpiresAt    uint64
	TokenId      []byte
	Destination  string
	Nullified    bool
}

// PaymentInstruction is an auto generated low-level Go binding around an user-defined struct.
type PaymentInstruction struct {
	RecipientAddress string
	TokenId          []byte
	Amount           *big.Int
	PaymentReference [32]byte
}

// ReissueFeeParams is an auto generated low-level Go binding around an user-defined struct.
type ReissueFeeParams struct {
	MaxFee      *big.Int
	FeeSchedule []FeeScheduleEntry
}

// Signature is an auto generated low-level Go binding around an user-defined struct.
type Signature struct {
	V uint8
	R [32]byte
	S [32]byte
}

// WalletAccount is an auto generated low-level Go binding around an user-defined struct.
type WalletAccount struct {
	SourceId       [32]byte
	AccountAddress string
}

// WalletPaymentsMetaData contains all meta data concerning the WalletPayments contract.
var WalletPaymentsMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"AccountAddressAlreadySet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AccountAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AccountIndexAlreadyUsed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AccountIndexHardened\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AccountIndexMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AccountNotRegistered\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AlreadyInProductionMode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AmountTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AnchorIndexOutOfBounds\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AnchorLimitExceeded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AnchorNonceRegression\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AnchorSetEmpty\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AttemptAlreadyConfirmed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AttemptCountMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AttemptNotSettled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AttemptStillOpen\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AttemptSuperseded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AuthorizationAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BlockReferenceMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BlockReferenceStale\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BtcConsensusParamsNotSet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotNullifyConsolidation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotNullifyPayment\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CommitmentMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ConfirmedAttemptMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CspAccountNotRegistered\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CustodianInstructionNotRepeated\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DispatchParamsMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DuplicateAnchor\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyFeeSchedule\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyProposerList\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EscrowProfileNotSet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EscrowsNotEnabled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Fdc2ProofPolicyNotSet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FeePoolAmountZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"required\",\"type\":\"uint256\"}],\"name\":\"FeePoolInsufficient\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"delay\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxDelay\",\"type\":\"uint256\"}],\"name\":\"FeeScheduleDelayTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FeeScheduleFullCapNotReached\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"}],\"name\":\"FeeScheduleLimitsNotSet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FeeScheduleNotSet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FeeSchedulesUnsupported\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"GovernedAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"GovernedAlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"GraceClosed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"GraceOpen\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"required\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"provided\",\"type\":\"uint256\"}],\"name\":\"InsufficientFee\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientTeeSignatures\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAccountAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAttestation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidBtcConsensusParams\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidBtcEscrowProfile\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidBtcEscrowTerms\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidBtcWalletParams\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidChangeAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidCspSourceSettings\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidFdc2ProofPolicy\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"InvalidFeeScheduleDelay\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"InvalidFeeScheduleFactor\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint8\",\"name\":\"maxEntries\",\"type\":\"uint8\"},{\"internalType\":\"uint16\",\"name\":\"maxDelaySeconds\",\"type\":\"uint16\"}],\"name\":\"InvalidFeeScheduleLimits\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidGrace\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPaymentCount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPaymentId\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPaymentInstructionCount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidProof\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRecipientAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRequestBody\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSequencePosition\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidXrpEscrowTerms\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LaneMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LaneTipAwaitsReissue\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LeaderExists\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LengthsMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MaxFeeNotExpected\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MaxFeeTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MaxFeeZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoNewAnchors\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoPendingReset\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NonceMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotEligible\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotLaneTip\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotSettled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NothingToSettle\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NullifiedPaymentsUnsupported\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyAuthorizationAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyExecutor\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyGovernance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyProductionOrPausedStatus\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyProjectOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlySystemExtensionId\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyWalletOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OperationAlreadyNullified\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OperationNotSupported\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OverrideAlreadyPending\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OwnerNotAllowed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PaymentAmountTooHigh\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PaymentAmountTooLow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PaymentAmountZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PaymentHashMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PaymentRangeInvalid\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PaymentToChangeAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PaymentToOwnAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PositionAlreadyConfirmed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ProposerAddressZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"}],\"name\":\"ProposerAlreadyListed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"}],\"name\":\"ProposerNotListed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ProposerNotWhitelisted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReissueDeclarationMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ScoreTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SettlementRangeInvalid\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"}],\"name\":\"SourceAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"SourceChainKeyTypeMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"}],\"name\":\"SourceDisabled\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"SourceIdZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"SourceKeyTypeNotSupported\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"SourceKeyTypeZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"SourceModelChainMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"SourceNetworkIdMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"SourceNetworkKeyTypeMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"}],\"name\":\"SourceNotRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"SourceOpTypeZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"SourcePaymentModelUnknown\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"StoredAnchorsChanged\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TimelockCallNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TimelockNotAllowedYet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TimelockValueNotAllowed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TokenIdUnsupported\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TooManyFeeScheduleEntries\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TooManyUnconfirmedOnLane\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"registry\",\"type\":\"address\"}],\"name\":\"UnknownWalletRegistry\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"}],\"name\":\"UnsupportedPaymentModel\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"}],\"name\":\"UnsupportedSourceId\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UsePaymentReissue\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ValueNotExpected\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"expectedNetwork\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"actualNetwork\",\"type\":\"uint8\"}],\"name\":\"WalletNetworkMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WalletNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WalletNotInProduction\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WrongKeyType\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WrongSigningAlgo\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"XrpEscrowNotFound\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"uint16\",\"name\":\"batchDeadlineSeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"maxOutputsPerPayment\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"scoreFreeChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxSweptInputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minFundingConfirmations\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"anchorSpendDepth\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"feeCeilingSatPerKvB\",\"type\":\"uint32\"}],\"indexed\":false,\"internalType\":\"structIBtcParams.BtcWalletParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"AccountBtcWalletParamsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"}],\"name\":\"AccountFeeScheduleCleared\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"factorBIPS\",\"type\":\"int16\"},{\"internalType\":\"uint16\",\"name\":\"delaySeconds\",\"type\":\"uint16\"}],\"indexed\":false,\"internalType\":\"structFeeScheduleEntry[]\",\"name\":\"feeSchedule\",\"type\":\"tuple[]\"}],\"name\":\"AccountFeeScheduleSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"proposers\",\"type\":\"address[]\"}],\"name\":\"AccountProposersSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint64[]\",\"name\":\"nullifiedPaymentIds\",\"type\":\"uint64[]\"}],\"name\":\"AttemptReplaced\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"walletRegistry\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"changeAddress\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"accountIndex\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"anchorCount\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"authorizationAddress\",\"type\":\"address\"}],\"name\":\"BtcAccountAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"walletRegistry\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"accountIndex\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"anchorCount\",\"type\":\"uint32\"}],\"name\":\"BtcAnchorsAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"anchorIndex\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"nonce\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"txid\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"nextAnchorTxid\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"nextAnchorVout\",\"type\":\"uint32\"}],\"name\":\"BtcAttemptSettled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"blockHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"height\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"medianTimePast\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"rateSatPerKvB\",\"type\":\"uint64\"}],\"indexed\":false,\"internalType\":\"structIBtcParams.BtcBlockReference\",\"name\":\"blockReference\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"attestedAt\",\"type\":\"uint64\"}],\"name\":\"BtcBlockReferenceRecorded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"ruleVersion\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"minPaymentAmountSat\",\"type\":\"uint32\"},{\"internalType\":\"uint16\",\"name\":\"dustRelayFeeSatPerKvB\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"batchDeadlineSeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"maxOutputsPerPayment\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"scoreFreeChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxSweptInputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minFundingConfirmations\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"anchorSpendDepth\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"feeReferenceWindowBlocks\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"blockReferenceMaxAgeBlocks\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"feeReferenceFloorSatPerKvB\",\"type\":\"uint32\"},{\"internalType\":\"uint16\",\"name\":\"feeTargetBIPS\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"feeEstimateTargetBlocks\",\"type\":\"uint8\"},{\"internalType\":\"uint16\",\"name\":\"feeRateMinBIPS\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"feeRateMaxBIPS\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"feeCeilingSatPerKvB\",\"type\":\"uint32\"}],\"indexed\":false,\"internalType\":\"structIBtcParams.BtcConsensusParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"BtcConsensusParamsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"preimageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"amount\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"}],\"name\":\"BtcEscrowEmitted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"opCommand\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"id\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"claimBackAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"rewardEpochId\",\"type\":\"uint24\"}],\"name\":\"CspFeeForwarded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"uint16\",\"name\":\"finalizationGraceSeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"proposerRedundancy\",\"type\":\"uint8\"},{\"internalType\":\"uint128\",\"name\":\"proposerFeeWei\",\"type\":\"uint128\"}],\"indexed\":false,\"internalType\":\"structICspProposals.CspSourceSettings\",\"name\":\"settings\",\"type\":\"tuple\"}],\"name\":\"CspSourceSettingsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"instructionId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"walletRegistry\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"opType\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"opCommand\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"}],\"name\":\"CustodianInstructionIssued\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"proposers\",\"type\":\"address[]\"}],\"name\":\"DefaultProposersAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"proposers\",\"type\":\"address[]\"}],\"name\":\"DefaultProposersRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"facetAddress\",\"type\":\"address\"},{\"internalType\":\"enumIDiamond.FacetCutAction\",\"name\":\"action\",\"type\":\"uint8\"},{\"internalType\":\"bytes4[]\",\"name\":\"functionSelectors\",\"type\":\"bytes4[]\"}],\"indexed\":false,\"internalType\":\"structIDiamond.FacetCut[]\",\"name\":\"_diamondCut\",\"type\":\"tuple[]\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_init\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"_calldata\",\"type\":\"bytes\"}],\"name\":\"DiamondCut\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"generation\",\"type\":\"uint64\"}],\"name\":\"EligibleAdvanced\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"counterparty\",\"type\":\"bytes\"}],\"name\":\"EscrowProfileSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"uint16\",\"name\":\"requiredTeeSignatures\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"thresholdBIPS\",\"type\":\"uint16\"}],\"indexed\":false,\"internalType\":\"structIFdc2ProofPolicy.ProofPolicy\",\"name\":\"policy\",\"type\":\"tuple\"}],\"name\":\"Fdc2ProofPolicySet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"}],\"name\":\"FeePoolCredited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"debited\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"}],\"name\":\"FeePoolDebited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"}],\"name\":\"FeePoolWithdrawn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32[]\",\"name\":\"sourceIds\",\"type\":\"bytes32[]\"}],\"name\":\"FeeScheduleLimitsCleared\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"uint16\",\"name\":\"maxDelaySeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"maxEntries\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"}],\"indexed\":false,\"internalType\":\"structIFeeSchedules.FeeScheduleLimitsInput[]\",\"name\":\"limits\",\"type\":\"tuple[]\"}],\"name\":\"FeeScheduleLimitsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"encodedCall\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"encodedCallHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"allowedAfterTimestamp\",\"type\":\"uint256\"}],\"name\":\"GovernanceCallTimelocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"initialGovernance\",\"type\":\"address\"}],\"name\":\"GovernanceInitialised\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"governanceSettings\",\"type\":\"address\"}],\"name\":\"GovernedProductionModeEntered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"enumICspInstructions.InstructionKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"fromPaymentId\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"emittedAt\",\"type\":\"uint64\"}],\"name\":\"InstructionEmitted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"packageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"chainCommitmentHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"settler\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"}],\"name\":\"InstructionSettled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"walletRegistry\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"authorizationAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"initialNonce\",\"type\":\"uint64\"}],\"name\":\"NativeNonceAccountAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"paymentId\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"reissueNumber\",\"type\":\"uint64\"}],\"name\":\"NativeNonceSigningRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"}],\"name\":\"OpenAttemptAbandoned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"}],\"name\":\"OperationNullified\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"paymentId\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"recipientAddress\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"tokenId\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"paymentReference\",\"type\":\"bytes32\"}],\"name\":\"PaymentQueued\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"projectId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"uint16\",\"name\":\"batchDeadlineSeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"maxOutputsPerPayment\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"scoreFreeChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxSweptInputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minFundingConfirmations\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"anchorSpendDepth\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"feeCeilingSatPerKvB\",\"type\":\"uint32\"}],\"indexed\":false,\"internalType\":\"structIBtcParams.BtcWalletParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"ProjectBtcWalletParamsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"projectId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"}],\"name\":\"ProjectFeeScheduleCleared\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"projectId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"factorBIPS\",\"type\":\"int16\"},{\"internalType\":\"uint16\",\"name\":\"delaySeconds\",\"type\":\"uint16\"}],\"indexed\":false,\"internalType\":\"structFeeScheduleEntry[]\",\"name\":\"feeSchedule\",\"type\":\"tuple[]\"}],\"name\":\"ProjectFeeScheduleSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"projectId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"proposers\",\"type\":\"address[]\"}],\"name\":\"ProjectProposersSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"packageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"envelopeHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"requestBlockNumber\",\"type\":\"uint64\"}],\"name\":\"ProposalContended\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"packageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"envelopeHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"requestBlockNumber\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"graceEndsAt\",\"type\":\"uint64\"}],\"name\":\"ProposalLeading\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"url\",\"type\":\"string\"}],\"name\":\"ProposerUrlSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint64[]\",\"name\":\"paymentIds\",\"type\":\"uint64[]\"}],\"name\":\"QueuedPaymentsNullified\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint64[]\",\"name\":\"nullifiedPaymentIds\",\"type\":\"uint64[]\"}],\"name\":\"ReissueEmitted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"firstSequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"lastSequencePosition\",\"type\":\"uint64\"}],\"name\":\"SequenceConfirmed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"packageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"chainCommitmentHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"instructionId\",\"type\":\"bytes32\"}],\"name\":\"SigningRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"custodianWallets\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"teeWallets\",\"type\":\"bool\"}],\"name\":\"SourceEscrowsEnabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32[]\",\"name\":\"sourceIds\",\"type\":\"bytes32[]\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"SourcesEnabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"keyType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"opType\",\"type\":\"bytes32\"},{\"internalType\":\"enumPaymentModel\",\"name\":\"paymentModel\",\"type\":\"uint8\"},{\"internalType\":\"enumISourceConfig.ChainKind\",\"name\":\"chainKind\",\"type\":\"uint8\"}],\"indexed\":false,\"internalType\":\"structISourceConfig.SourceRegistration[]\",\"name\":\"registrations\",\"type\":\"tuple[]\"}],\"name\":\"SourcesRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"encodedCallHash\",\"type\":\"bytes32\"}],\"name\":\"TimelockedGovernanceCallCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"encodedCallHash\",\"type\":\"bytes32\"}],\"name\":\"TimelockedGovernanceCallExecuted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"paymentId\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"reissueNumber\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"maxFee\",\"type\":\"uint256\"}],\"name\":\"XrpEscrowInstructed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"paymentId\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"reissueNumber\",\"type\":\"uint64\"}],\"name\":\"XrpEscrowNullified\",\"type\":\"event\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signingPolicySignatures\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"teeSignatures\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"cosignerSignatures\",\"type\":\"tuple[]\"}],\"internalType\":\"structIFdc2Verification.Fdc2Signatures\",\"name\":\"signatures\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"attestationType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint16\",\"name\":\"thresholdBIPS\",\"type\":\"uint16\"},{\"internalType\":\"address\",\"name\":\"proofOwner\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"cosigners\",\"type\":\"address[]\"},{\"internalType\":\"uint64\",\"name\":\"cosignersThreshold\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"timestamp\",\"type\":\"uint64\"}],\"internalType\":\"structIFdc2Hub.Fdc2ResponseHeader\",\"name\":\"header\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"accountIndex\",\"type\":\"uint32\"},{\"internalType\":\"bytes[]\",\"name\":\"publicKeys\",\"type\":\"bytes[]\"},{\"internalType\":\"uint64\",\"name\":\"threshold\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"genesisTxid\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"genesisVout\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcAccountConfigured.Anchor[]\",\"name\":\"anchors\",\"type\":\"tuple[]\"}],\"internalType\":\"structIBtcAccountConfigured.RequestBody\",\"name\":\"requestBody\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"enumIBtcAccountConfigured.BtcAccountStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"changeAddress\",\"type\":\"string\"}],\"internalType\":\"structIBtcAccountConfigured.ResponseBody\",\"name\":\"responseBody\",\"type\":\"tuple\"}],\"internalType\":\"structIBtcAccountConfigured.Proof\",\"name\":\"_proof\",\"type\":\"tuple\"}],\"name\":\"addAnchors\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_walletRegistry\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signingPolicySignatures\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"teeSignatures\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"cosignerSignatures\",\"type\":\"tuple[]\"}],\"internalType\":\"structIFdc2Verification.Fdc2Signatures\",\"name\":\"signatures\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"attestationType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint16\",\"name\":\"thresholdBIPS\",\"type\":\"uint16\"},{\"internalType\":\"address\",\"name\":\"proofOwner\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"cosigners\",\"type\":\"address[]\"},{\"internalType\":\"uint64\",\"name\":\"cosignersThreshold\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"timestamp\",\"type\":\"uint64\"}],\"internalType\":\"structIFdc2Hub.Fdc2ResponseHeader\",\"name\":\"header\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"accountIndex\",\"type\":\"uint32\"},{\"internalType\":\"bytes[]\",\"name\":\"publicKeys\",\"type\":\"bytes[]\"},{\"internalType\":\"uint64\",\"name\":\"threshold\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"genesisTxid\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"genesisVout\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcAccountConfigured.Anchor[]\",\"name\":\"anchors\",\"type\":\"tuple[]\"}],\"internalType\":\"structIBtcAccountConfigured.RequestBody\",\"name\":\"requestBody\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"enumIBtcAccountConfigured.BtcAccountStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"changeAddress\",\"type\":\"string\"}],\"internalType\":\"structIBtcAccountConfigured.ResponseBody\",\"name\":\"responseBody\",\"type\":\"tuple\"}],\"internalType\":\"structIBtcAccountConfigured.Proof\",\"name\":\"_proof\",\"type\":\"tuple\"},{\"internalType\":\"address\",\"name\":\"_authorizationAddress\",\"type\":\"address\"}],\"name\":\"addBtcAccount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"_proposers\",\"type\":\"address[]\"}],\"name\":\"addDefaultProposers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_walletRegistry\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signingPolicySignatures\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"teeSignatures\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"cosignerSignatures\",\"type\":\"tuple[]\"}],\"internalType\":\"structIFdc2Verification.Fdc2Signatures\",\"name\":\"signatures\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"attestationType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint16\",\"name\":\"thresholdBIPS\",\"type\":\"uint16\"},{\"internalType\":\"address\",\"name\":\"proofOwner\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"cosigners\",\"type\":\"address[]\"},{\"internalType\":\"uint64\",\"name\":\"cosignersThreshold\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"timestamp\",\"type\":\"uint64\"}],\"internalType\":\"structIFdc2Hub.Fdc2ResponseHeader\",\"name\":\"header\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"},{\"internalType\":\"bytes[]\",\"name\":\"publicKeys\",\"type\":\"bytes[]\"},{\"internalType\":\"uint64\",\"name\":\"threshold\",\"type\":\"uint64\"}],\"internalType\":\"structINativeNonceAccountConfigured.RequestBody\",\"name\":\"requestBody\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"enumINativeNonceAccountConfigured.NativeNonceAccountStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"uint64\",\"name\":\"sequence\",\"type\":\"uint64\"}],\"internalType\":\"structINativeNonceAccountConfigured.ResponseBody\",\"name\":\"responseBody\",\"type\":\"tuple\"}],\"internalType\":\"structINativeNonceAccountConfigured.Proof\",\"name\":\"_proof\",\"type\":\"tuple\"},{\"internalType\":\"address\",\"name\":\"_authorizationAddress\",\"type\":\"address\"}],\"name\":\"addNativeNonceAccount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_encodedCall\",\"type\":\"bytes\"}],\"name\":\"cancelGovernanceCall\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"clearAccountBtcWalletParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"clearAccountFeeSchedule\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"clearAccountProposers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_sourceIds\",\"type\":\"bytes32[]\"}],\"name\":\"clearFeeScheduleLimits\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_projectId\",\"type\":\"bytes32\"}],\"name\":\"clearProjectBtcWalletParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_projectId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"clearProjectFeeSchedule\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_projectId\",\"type\":\"bytes32\"}],\"name\":\"clearProjectProposers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"enumEmissionMode\",\"name\":\"_mode\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"_maxFee\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_claimBackAddress\",\"type\":\"address\"}],\"name\":\"consolidate\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_operationId\",\"type\":\"uint64\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"preimageHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes\",\"name\":\"tokenId\",\"type\":\"bytes\"}],\"internalType\":\"structIEscrows.EscrowTerms\",\"name\":\"_terms\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"_maxFee\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_claimBackAddress\",\"type\":\"address\"}],\"name\":\"createEscrow\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_operationId\",\"type\":\"uint64\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"creditFeePool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"custodianWalletManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"facetAddress\",\"type\":\"address\"},{\"internalType\":\"enumIDiamond.FacetCutAction\",\"name\":\"action\",\"type\":\"uint8\"},{\"internalType\":\"bytes4[]\",\"name\":\"functionSelectors\",\"type\":\"bytes4[]\"}],\"internalType\":\"structIDiamond.FacetCut[]\",\"name\":\"_diamondCut\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"_init\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_calldata\",\"type\":\"bytes\"}],\"name\":\"diamondCut\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_encodedCall\",\"type\":\"bytes\"}],\"name\":\"executeGovernanceCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"_functionSelector\",\"type\":\"bytes4\"}],\"name\":\"facetAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"facetAddress_\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"facetAddresses\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"facetAddresses_\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_facet\",\"type\":\"address\"}],\"name\":\"facetFunctionSelectors\",\"outputs\":[{\"internalType\":\"bytes4[]\",\"name\":\"facetFunctionSelectors_\",\"type\":\"bytes4[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"facets\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"facetAddress\",\"type\":\"address\"},{\"internalType\":\"bytes4[]\",\"name\":\"functionSelectors\",\"type\":\"bytes4[]\"}],\"internalType\":\"structIDiamondLoupe.Facet[]\",\"name\":\"facets_\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fdc2Hub\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fdc2RequestFeeConfigurations\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fdc2Verification\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signingPolicySignatures\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"teeSignatures\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"cosignerSignatures\",\"type\":\"tuple[]\"}],\"internalType\":\"structIFdc2Verification.Fdc2Signatures\",\"name\":\"signatures\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"attestationType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint16\",\"name\":\"thresholdBIPS\",\"type\":\"uint16\"},{\"internalType\":\"address\",\"name\":\"proofOwner\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"cosigners\",\"type\":\"address[]\"},{\"internalType\":\"uint64\",\"name\":\"cosignersThreshold\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"timestamp\",\"type\":\"uint64\"}],\"internalType\":\"structIFdc2Hub.Fdc2ResponseHeader\",\"name\":\"header\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"senderAddress\",\"type\":\"string\"},{\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"eligibleGeneration\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"packageHash\",\"type\":\"bytes32\"}],\"internalType\":\"structICspProposalCheck.RequestBody\",\"name\":\"requestBody\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"proposerAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"paymentCount\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"chainCommitmentHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"envelopeHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"requestBlockNumber\",\"type\":\"uint64\"},{\"internalType\":\"uint128\",\"name\":\"fee\",\"type\":\"uint128\"}],\"internalType\":\"structICspProposalCheck.ResponseBody\",\"name\":\"responseBody\",\"type\":\"tuple\"}],\"internalType\":\"structICspProposalCheck.Proof\",\"name\":\"_proof\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"confirmedAttempt\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"txid\",\"type\":\"bytes32\"}],\"internalType\":\"structIBtcAccounts.BtcConfirmedAttemptCommitment\",\"name\":\"_commitment\",\"type\":\"tuple\"}],\"name\":\"finalizeConfirmedAttempt\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signingPolicySignatures\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"teeSignatures\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"cosignerSignatures\",\"type\":\"tuple[]\"}],\"internalType\":\"structIFdc2Verification.Fdc2Signatures\",\"name\":\"signatures\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"attestationType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint16\",\"name\":\"thresholdBIPS\",\"type\":\"uint16\"},{\"internalType\":\"address\",\"name\":\"proofOwner\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"cosigners\",\"type\":\"address[]\"},{\"internalType\":\"uint64\",\"name\":\"cosignersThreshold\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"timestamp\",\"type\":\"uint64\"}],\"internalType\":\"structIFdc2Hub.Fdc2ResponseHeader\",\"name\":\"header\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"senderAddress\",\"type\":\"string\"},{\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"eligibleGeneration\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"packageHash\",\"type\":\"bytes32\"}],\"internalType\":\"structICspProposalCheck.RequestBody\",\"name\":\"requestBody\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"proposerAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"paymentCount\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"chainCommitmentHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"envelopeHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"requestBlockNumber\",\"type\":\"uint64\"},{\"internalType\":\"uint128\",\"name\":\"fee\",\"type\":\"uint128\"}],\"internalType\":\"structICspProposalCheck.ResponseBody\",\"name\":\"responseBody\",\"type\":\"tuple\"}],\"internalType\":\"structICspProposalCheck.Proof\",\"name\":\"_proof\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"anchorIndex\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"nonce\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"nextAnchorVout\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"txid\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"nextAnchorTxid\",\"type\":\"bytes32\"}],\"internalType\":\"structIBtcAccounts.BtcProposalCommitment\",\"name\":\"_commitment\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"blockHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"height\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"medianTimePast\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"rateSatPerKvB\",\"type\":\"uint64\"}],\"internalType\":\"structIBtcParams.BtcBlockReference\",\"name\":\"_blockReference\",\"type\":\"tuple\"}],\"name\":\"finalizeProposal\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"flareSystemsManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"flareTeeManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getAccountBtcWalletParams\",\"outputs\":[{\"components\":[{\"internalType\":\"uint16\",\"name\":\"batchDeadlineSeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"maxOutputsPerPayment\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"scoreFreeChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxSweptInputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minFundingConfirmations\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"anchorSpendDepth\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"feeCeilingSatPerKvB\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcParams.BtcWalletParams\",\"name\":\"_params\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getAccountFeeSchedule\",\"outputs\":[{\"components\":[{\"internalType\":\"int16\",\"name\":\"factorBIPS\",\"type\":\"int16\"},{\"internalType\":\"uint16\",\"name\":\"delaySeconds\",\"type\":\"uint16\"}],\"internalType\":\"structFeeScheduleEntry[]\",\"name\":\"_feeSchedule\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getAccountIndex\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"_accountIndex\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getAccountProposers\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_proposers\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getAccountPublicKeys\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_threshold\",\"type\":\"uint64\"},{\"internalType\":\"bytes[]\",\"name\":\"_publicKeys\",\"type\":\"bytes[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getAccountRegistrationBlock\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_registrationBlock\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAddressUpdater\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint32\",\"name\":\"_anchorIndex\",\"type\":\"uint32\"}],\"name\":\"getAnchor\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"genesisTxid\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"genesisVout\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"nextNonce\",\"type\":\"uint64\"}],\"internalType\":\"structIBtcAccounts.BtcAnchor\",\"name\":\"_anchor\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getAnchorCount\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"_anchorCount\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_sequencePosition\",\"type\":\"uint64\"}],\"name\":\"getAttemptCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_attemptCount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_sequencePosition\",\"type\":\"uint64\"}],\"name\":\"getAttempts\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"packageHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"chainCommitmentHash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"settledAt\",\"type\":\"uint64\"},{\"internalType\":\"uint128\",\"name\":\"fee\",\"type\":\"uint128\"}],\"internalType\":\"structICspInstructions.Attempt[]\",\"name\":\"_attempts\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_sequencePosition\",\"type\":\"uint64\"}],\"name\":\"getAuthorisedFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_authorisedFee\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getAuthorizationAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"_authorizationAddress\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_sequencePosition\",\"type\":\"uint64\"}],\"name\":\"getBtcAttemptCommitments\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"txid\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"nextAnchorTxid\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"nextAnchorVout\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcAccounts.BtcAttemptCommitment[]\",\"name\":\"_commitments\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_sequencePosition\",\"type\":\"uint64\"}],\"name\":\"getBtcAttempts\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"packageHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"chainCommitmentHash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"settledAt\",\"type\":\"uint64\"},{\"internalType\":\"uint128\",\"name\":\"fee\",\"type\":\"uint128\"}],\"internalType\":\"structICspInstructions.Attempt[]\",\"name\":\"_attempts\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"txid\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"nextAnchorTxid\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"nextAnchorVout\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcAccounts.BtcAttemptCommitment[]\",\"name\":\"_commitments\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getBtcBlockReference\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"blockHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"height\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"medianTimePast\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"rateSatPerKvB\",\"type\":\"uint64\"}],\"internalType\":\"structIBtcParams.BtcBlockReference\",\"name\":\"_blockReference\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_attestedAt\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getBtcConsensusParams\",\"outputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"ruleVersion\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"minPaymentAmountSat\",\"type\":\"uint32\"},{\"internalType\":\"uint16\",\"name\":\"dustRelayFeeSatPerKvB\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"batchDeadlineSeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"maxOutputsPerPayment\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"scoreFreeChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxSweptInputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minFundingConfirmations\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"anchorSpendDepth\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"feeReferenceWindowBlocks\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"blockReferenceMaxAgeBlocks\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"feeReferenceFloorSatPerKvB\",\"type\":\"uint32\"},{\"internalType\":\"uint16\",\"name\":\"feeTargetBIPS\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"feeEstimateTargetBlocks\",\"type\":\"uint8\"},{\"internalType\":\"uint16\",\"name\":\"feeRateMinBIPS\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"feeRateMaxBIPS\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"feeCeilingSatPerKvB\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcParams.BtcConsensusParams\",\"name\":\"_params\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getBtcEligibleState\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"generation\",\"type\":\"uint64\"}],\"internalType\":\"structICspInstructions.Eligible\",\"name\":\"_eligible\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"enumICspInstructions.InstructionKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"lane\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"emittedAt\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"fromPaymentId\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"toPaymentId\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"settled\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"nullified\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"nullifiedBeforeSettlement\",\"type\":\"bool\"}],\"internalType\":\"structICspInstructions.InstructionRecord\",\"name\":\"_instruction\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"packageHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"chainCommitmentHash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"settledAt\",\"type\":\"uint64\"},{\"internalType\":\"uint128\",\"name\":\"fee\",\"type\":\"uint128\"}],\"internalType\":\"structICspInstructions.Attempt[]\",\"name\":\"_attempts\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"txid\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"nextAnchorTxid\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"nextAnchorVout\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcAccounts.BtcAttemptCommitment[]\",\"name\":\"_commitments\",\"type\":\"tuple[]\"},{\"internalType\":\"uint64\",\"name\":\"_nonce\",\"type\":\"uint64\"},{\"internalType\":\"uint256\",\"name\":\"_feeLimit\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_sequencePosition\",\"type\":\"uint64\"}],\"name\":\"getBtcEscrowTerms\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"preimageHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"amount\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes\",\"name\":\"counterparty\",\"type\":\"bytes\"}],\"internalType\":\"structIBtcEscrows.BtcEscrowTerms\",\"name\":\"_terms\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_sequencePosition\",\"type\":\"uint64\"}],\"name\":\"getBtcInstructionNonce\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_nonce\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getBtcLaneStates\",\"outputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"genesisTxid\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"genesisVout\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"nextNonce\",\"type\":\"uint64\"}],\"internalType\":\"structIBtcAccounts.BtcAnchor\",\"name\":\"anchor\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"used\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"}],\"internalType\":\"structICspInstructions.LaneUse\",\"name\":\"lastSettled\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"unconfirmed\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"enumICspInstructions.InstructionKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"lane\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"emittedAt\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"fromPaymentId\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"toPaymentId\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"settled\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"nullified\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"nullifiedBeforeSettlement\",\"type\":\"bool\"}],\"internalType\":\"structICspInstructions.InstructionRecord\",\"name\":\"instruction\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"nonce\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"packageHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"chainCommitmentHash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"settledAt\",\"type\":\"uint64\"},{\"internalType\":\"uint128\",\"name\":\"fee\",\"type\":\"uint128\"}],\"internalType\":\"structICspInstructions.Attempt[]\",\"name\":\"attempts\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"txid\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"nextAnchorTxid\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"nextAnchorVout\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcAccounts.BtcAttemptCommitment[]\",\"name\":\"commitments\",\"type\":\"tuple[]\"}],\"internalType\":\"structIBtcAccountStates.BtcLaneState[]\",\"name\":\"_lanes\",\"type\":\"tuple[]\"},{\"internalType\":\"uint64\",\"name\":\"_nextUnconfirmedPosition\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"_nextSequencePosition\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_generation\",\"type\":\"uint64\"}],\"name\":\"getBtcLeader\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lane\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"graceEndsAt\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"paymentCount\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"blockReferenceHeight\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"packageHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"chainCommitmentHash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"requestBlockNumber\",\"type\":\"uint64\"},{\"internalType\":\"uint128\",\"name\":\"fee\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"score\",\"type\":\"uint128\"}],\"internalType\":\"structICspProposals.Leader\",\"name\":\"_leader\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"anchorIndex\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"nonce\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"nextAnchorVout\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"txid\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"nextAnchorTxid\",\"type\":\"bytes32\"}],\"internalType\":\"structIBtcAccounts.BtcProposalCommitment\",\"name\":\"_commitment\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getBtcParams\",\"outputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"ruleVersion\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"minPaymentAmountSat\",\"type\":\"uint32\"},{\"internalType\":\"uint16\",\"name\":\"dustRelayFeeSatPerKvB\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"batchDeadlineSeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"maxOutputsPerPayment\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"scoreFreeChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxSweptInputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minFundingConfirmations\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"anchorSpendDepth\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"feeReferenceWindowBlocks\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"blockReferenceMaxAgeBlocks\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"feeReferenceFloorSatPerKvB\",\"type\":\"uint32\"},{\"internalType\":\"uint16\",\"name\":\"feeTargetBIPS\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"feeEstimateTargetBlocks\",\"type\":\"uint8\"},{\"internalType\":\"uint16\",\"name\":\"feeRateMinBIPS\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"feeRateMaxBIPS\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"feeCeilingSatPerKvB\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcParams.BtcConsensusParams\",\"name\":\"_params\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_generation\",\"type\":\"uint64\"}],\"name\":\"getBtcProposalCommitment\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"anchorIndex\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"nonce\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"nextAnchorVout\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"txid\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"nextAnchorTxid\",\"type\":\"bytes32\"}],\"internalType\":\"structIBtcAccounts.BtcProposalCommitment\",\"name\":\"_commitment\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getChainKind\",\"outputs\":[{\"internalType\":\"enumISourceConfig.ChainKind\",\"name\":\"_chainKind\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getChangeAddress\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"_changeAddress\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_walletRegistry\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"_accountIndex\",\"type\":\"uint32\"}],\"name\":\"getCspAccount\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getCspAccountWallet\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"_walletRegistry\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"_accountIndex\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getCspSourceSettings\",\"outputs\":[{\"components\":[{\"internalType\":\"uint16\",\"name\":\"finalizationGraceSeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"proposerRedundancy\",\"type\":\"uint8\"},{\"internalType\":\"uint128\",\"name\":\"proposerFeeWei\",\"type\":\"uint128\"}],\"internalType\":\"structICspProposals.CspSourceSettings\",\"name\":\"_settings\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getDefaultProposers\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_proposers\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getEffectiveFeeSchedule\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"_feeSchedule\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getEffectiveProposers\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_proposers\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getEligible\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"generation\",\"type\":\"uint64\"}],\"internalType\":\"structICspInstructions.Eligible\",\"name\":\"_eligible\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_operationId\",\"type\":\"uint64\"}],\"name\":\"getEscrow\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"preimageHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes\",\"name\":\"tokenId\",\"type\":\"bytes\"}],\"internalType\":\"structIEscrows.EscrowTerms\",\"name\":\"_terms\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getEscrowProfile\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"_counterparty\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFdc2ProofPolicy\",\"outputs\":[{\"components\":[{\"internalType\":\"uint16\",\"name\":\"requiredTeeSignatures\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"thresholdBIPS\",\"type\":\"uint16\"}],\"internalType\":\"structIFdc2ProofPolicy.ProofPolicy\",\"name\":\"_policy\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getFeePool\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_reserved\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getFeeScheduleLimits\",\"outputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"maxEntries\",\"type\":\"uint8\"},{\"internalType\":\"uint16\",\"name\":\"maxDelaySeconds\",\"type\":\"uint16\"}],\"internalType\":\"structIFeeSchedules.FeeScheduleLimits\",\"name\":\"_config\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_generation\",\"type\":\"uint64\"}],\"name\":\"getFinalizedHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"_packageHash\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getInitialNonce\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_initialNonce\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_sequencePosition\",\"type\":\"uint64\"}],\"name\":\"getInstruction\",\"outputs\":[{\"components\":[{\"internalType\":\"enumICspInstructions.InstructionKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"lane\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"emittedAt\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"fromPaymentId\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"toPaymentId\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"settled\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"nullified\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"nullifiedBeforeSettlement\",\"type\":\"bool\"}],\"internalType\":\"structICspInstructions.InstructionRecord\",\"name\":\"_instruction\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getKeyType\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"_keyType\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint32\",\"name\":\"_lane\",\"type\":\"uint32\"}],\"name\":\"getLaneLastSettled\",\"outputs\":[{\"components\":[{\"internalType\":\"bool\",\"name\":\"used\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"}],\"internalType\":\"structICspInstructions.LaneUse\",\"name\":\"_use\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_generation\",\"type\":\"uint64\"}],\"name\":\"getLeader\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lane\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"graceEndsAt\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"paymentCount\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"blockReferenceHeight\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"packageHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"chainCommitmentHash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"requestBlockNumber\",\"type\":\"uint64\"},{\"internalType\":\"uint128\",\"name\":\"fee\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"score\",\"type\":\"uint128\"}],\"internalType\":\"structICspProposals.Leader\",\"name\":\"_leader\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNetwork\",\"outputs\":[{\"internalType\":\"enumIExternalNetwork.Network\",\"name\":\"_network\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getNextPaymentId\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_nextPaymentId\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_sequencePosition\",\"type\":\"uint64\"}],\"name\":\"getNextPaymentIdAfter\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_nextPaymentId\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getNextSequencePosition\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_nextSequencePosition\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getNextUnconfirmedPosition\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_nextUnconfirmedPosition\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getNextUnconsumedPaymentId\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_nextUnconsumedPaymentId\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_sequencePosition\",\"type\":\"uint64\"}],\"name\":\"getNullifiedPaymentIds\",\"outputs\":[{\"internalType\":\"uint64[]\",\"name\":\"_nullifiedPaymentIds\",\"type\":\"uint64[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_fromPaymentId\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"_count\",\"type\":\"uint32\"}],\"name\":\"getNullifiedPaymentIdsInRange\",\"outputs\":[{\"internalType\":\"uint64[]\",\"name\":\"_nullifiedPaymentIds\",\"type\":\"uint64[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getOpType\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"_opType\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_operationId\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"_nullify\",\"type\":\"bool\"}],\"name\":\"getOperationFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_fee\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"_opCommand\",\"type\":\"bytes32\"}],\"name\":\"getPaymentFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_fee\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_paymentId\",\"type\":\"uint64\"}],\"name\":\"getPaymentHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"_paymentHash\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getPaymentModel\",\"outputs\":[{\"internalType\":\"enumPaymentModel\",\"name\":\"_paymentModel\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint32\",\"name\":\"_maxCount\",\"type\":\"uint32\"}],\"name\":\"getPendingPayments\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_nextUnconsumedPaymentId\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"_nextPaymentId\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"recipientAddress\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"tokenId\",\"type\":\"bytes\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"},{\"internalType\":\"bytes32\",\"name\":\"paymentReference\",\"type\":\"bytes32\"}],\"internalType\":\"structICspQueue.QueuedPayment[]\",\"name\":\"_payments\",\"type\":\"tuple[]\"},{\"internalType\":\"uint64[]\",\"name\":\"_nullifiedPaymentIds\",\"type\":\"uint64[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getPendingResets\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"attempt\",\"type\":\"uint32\"}],\"internalType\":\"structICspInstructions.PendingReset[]\",\"name\":\"_pendingResets\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_projectId\",\"type\":\"bytes32\"}],\"name\":\"getProjectBtcWalletParams\",\"outputs\":[{\"components\":[{\"internalType\":\"uint16\",\"name\":\"batchDeadlineSeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"maxOutputsPerPayment\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"scoreFreeChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxSweptInputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minFundingConfirmations\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"anchorSpendDepth\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"feeCeilingSatPerKvB\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcParams.BtcWalletParams\",\"name\":\"_params\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_projectId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getProjectFeeSchedule\",\"outputs\":[{\"components\":[{\"internalType\":\"int16\",\"name\":\"factorBIPS\",\"type\":\"int16\"},{\"internalType\":\"uint16\",\"name\":\"delaySeconds\",\"type\":\"uint16\"}],\"internalType\":\"structFeeScheduleEntry[]\",\"name\":\"_feeSchedule\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_projectId\",\"type\":\"bytes32\"}],\"name\":\"getProjectProposers\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_proposers\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_proposer\",\"type\":\"address\"}],\"name\":\"getProposerUrl\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"_url\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_paymentId\",\"type\":\"uint64\"}],\"name\":\"getQueuedPayment\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"recipientAddress\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"tokenId\",\"type\":\"bytes\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"},{\"internalType\":\"bytes32\",\"name\":\"paymentReference\",\"type\":\"bytes32\"}],\"internalType\":\"structICspQueue.QueuedPayment\",\"name\":\"_payment\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_fromPaymentId\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"_count\",\"type\":\"uint32\"}],\"name\":\"getQueuedPayments\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"recipientAddress\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"tokenId\",\"type\":\"bytes\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"},{\"internalType\":\"bytes32\",\"name\":\"paymentReference\",\"type\":\"bytes32\"}],\"internalType\":\"structICspQueue.QueuedPayment[]\",\"name\":\"_payments\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRegisteredSourceIds\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_sourceIds\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_id\",\"type\":\"uint64\"}],\"name\":\"getRequestSigningFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_fee\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_paymentId\",\"type\":\"uint64\"}],\"name\":\"getSettledBatch\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"fromPaymentId\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"toPaymentId\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"}],\"internalType\":\"structICspQueue.SettledBatch\",\"name\":\"_batch\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_generation\",\"type\":\"uint64\"}],\"name\":\"getSettlementCost\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_cost\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getSourceConfig\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"keyType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"opType\",\"type\":\"bytes32\"},{\"internalType\":\"enumPaymentModel\",\"name\":\"paymentModel\",\"type\":\"uint8\"},{\"internalType\":\"enumISourceConfig.ChainKind\",\"name\":\"chainKind\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"registered\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"custodianEscrows\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"teeEscrows\",\"type\":\"bool\"}],\"internalType\":\"structISourceConfig.Source\",\"name\":\"_source\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_walletRegistry\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletAccounts\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount[]\",\"name\":\"_walletAccounts\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getWalletId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"getWalletRegistry\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"_walletRegistry\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_registry\",\"type\":\"address\"}],\"name\":\"getWalletRegistryKind\",\"outputs\":[{\"internalType\":\"enumRegistryKind\",\"name\":\"_kind\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_paymentId\",\"type\":\"uint64\"}],\"name\":\"getXrpEscrow\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"preimageHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes\",\"name\":\"tokenId\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"destination\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"nullified\",\"type\":\"bool\"}],\"internalType\":\"structIXrpEscrows.XrpEscrowTerms\",\"name\":\"_terms\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"governance\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"governanceSettings\",\"outputs\":[{\"internalType\":\"contractIGovernanceSettings\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"address\",\"name\":\"_proposer\",\"type\":\"address\"}],\"name\":\"isAllowedProposer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isExecutor\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"_address\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_otherAddress\",\"type\":\"string\"}],\"name\":\"isSameAddress\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_same\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"isSourceEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_enabled\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"isSourceRegistered\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_registered\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"_address\",\"type\":\"string\"}],\"name\":\"isValidAddress\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_valid\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_operationId\",\"type\":\"uint64\"},{\"internalType\":\"uint256\",\"name\":\"_maxFee\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_claimBackAddress\",\"type\":\"address\"}],\"name\":\"nullifyOperation\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"_attempt\",\"type\":\"uint32\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"recipientAddress\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"tokenId\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"paymentReference\",\"type\":\"bytes32\"}],\"internalType\":\"structPaymentInstruction\",\"name\":\"_paymentInstruction\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"_maxFee\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_claimBackAddress\",\"type\":\"address\"}],\"name\":\"pay\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_paymentId\",\"type\":\"uint64\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"productionMode\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signingPolicySignatures\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"teeSignatures\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"cosignerSignatures\",\"type\":\"tuple[]\"}],\"internalType\":\"structIFdc2Verification.Fdc2Signatures\",\"name\":\"signatures\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"attestationType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint16\",\"name\":\"thresholdBIPS\",\"type\":\"uint16\"},{\"internalType\":\"address\",\"name\":\"proofOwner\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"cosigners\",\"type\":\"address[]\"},{\"internalType\":\"uint64\",\"name\":\"cosignersThreshold\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"timestamp\",\"type\":\"uint64\"}],\"internalType\":\"structIFdc2Hub.Fdc2ResponseHeader\",\"name\":\"header\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"blockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structIBtcBlockReference.RequestBody\",\"name\":\"requestBody\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"height\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"medianTimePast\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"rateSatPerKvB\",\"type\":\"uint64\"}],\"internalType\":\"structIBtcBlockReference.ResponseBody\",\"name\":\"responseBody\",\"type\":\"tuple\"}],\"internalType\":\"structIBtcBlockReference.Proof\",\"name\":\"_proof\",\"type\":\"tuple\"}],\"name\":\"recordBtcBlockReference\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_recorded\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"}],\"name\":\"refreshEligible\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_moved\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"keyType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"opType\",\"type\":\"bytes32\"},{\"internalType\":\"enumPaymentModel\",\"name\":\"paymentModel\",\"type\":\"uint8\"},{\"internalType\":\"enumISourceConfig.ChainKind\",\"name\":\"chainKind\",\"type\":\"uint8\"}],\"internalType\":\"structISourceConfig.SourceRegistration[]\",\"name\":\"_registrations\",\"type\":\"tuple[]\"}],\"name\":\"registerSources\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_paymentId\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"recipientAddress\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"tokenId\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"paymentReference\",\"type\":\"bytes32\"}],\"internalType\":\"structPaymentInstruction[]\",\"name\":\"_retainedInstructions\",\"type\":\"tuple[]\"},{\"internalType\":\"uint64[]\",\"name\":\"_nullifiedPaymentIds\",\"type\":\"uint64[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"maxFee\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"factorBIPS\",\"type\":\"int16\"},{\"internalType\":\"uint16\",\"name\":\"delaySeconds\",\"type\":\"uint16\"}],\"internalType\":\"structFeeScheduleEntry[]\",\"name\":\"feeSchedule\",\"type\":\"tuple[]\"}],\"internalType\":\"structReissueFeeParams\",\"name\":\"_reissueFeeParams\",\"type\":\"tuple\"},{\"internalType\":\"address\",\"name\":\"_claimBackAddress\",\"type\":\"address\"}],\"name\":\"reissue\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_finalized\",\"type\":\"bool\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_operationId\",\"type\":\"uint64\"},{\"internalType\":\"uint256\",\"name\":\"_maxFee\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_claimBackAddress\",\"type\":\"address\"}],\"name\":\"reissueOperation\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"_attempt\",\"type\":\"uint32\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"_proposers\",\"type\":\"address[]\"}],\"name\":\"removeDefaultProposers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_walletRegistry\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"_accountIndex\",\"type\":\"uint32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"genesisTxid\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"genesisVout\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcAccountConfigured.Anchor[]\",\"name\":\"_anchors\",\"type\":\"tuple[]\"},{\"internalType\":\"address[]\",\"name\":\"_teeIds\",\"type\":\"address[]\"},{\"internalType\":\"address\",\"name\":\"_proofOwner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_claimBackAddress\",\"type\":\"address\"}],\"name\":\"requestBtcAccountConfiguredAttestation\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_walletRegistry\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"_accountAddress\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"_teeIds\",\"type\":\"address[]\"},{\"internalType\":\"address\",\"name\":\"_proofOwner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_claimBackAddress\",\"type\":\"address\"}],\"name\":\"requestNativeNonceAccountConfiguredAttestation\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_paymentId\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"recipientAddress\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"tokenId\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"paymentReference\",\"type\":\"bytes32\"}],\"internalType\":\"structPaymentInstruction\",\"name\":\"_paymentInstruction\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"_maxFee\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"_feeSchedule\",\"type\":\"bytes\"}],\"name\":\"requestNativeNonceSigning\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_sequencePosition\",\"type\":\"uint64\"}],\"name\":\"requestSigning\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rewardManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint16\",\"name\":\"batchDeadlineSeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"maxOutputsPerPayment\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"scoreFreeChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxSweptInputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minFundingConfirmations\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"anchorSpendDepth\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"feeCeilingSatPerKvB\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcParams.BtcWalletParams\",\"name\":\"_params\",\"type\":\"tuple\"}],\"name\":\"setAccountBtcWalletParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"factorBIPS\",\"type\":\"int16\"},{\"internalType\":\"uint16\",\"name\":\"delaySeconds\",\"type\":\"uint16\"}],\"internalType\":\"structFeeScheduleEntry[]\",\"name\":\"_feeSchedule\",\"type\":\"tuple[]\"}],\"name\":\"setAccountFeeSchedule\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"address[]\",\"name\":\"_proposers\",\"type\":\"address[]\"}],\"name\":\"setAccountProposers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"ruleVersion\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"minPaymentAmountSat\",\"type\":\"uint32\"},{\"internalType\":\"uint16\",\"name\":\"dustRelayFeeSatPerKvB\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"batchDeadlineSeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"maxOutputsPerPayment\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"scoreFreeChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxSweptInputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minFundingConfirmations\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"anchorSpendDepth\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"feeReferenceWindowBlocks\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"blockReferenceMaxAgeBlocks\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"feeReferenceFloorSatPerKvB\",\"type\":\"uint32\"},{\"internalType\":\"uint16\",\"name\":\"feeTargetBIPS\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"feeEstimateTargetBlocks\",\"type\":\"uint8\"},{\"internalType\":\"uint16\",\"name\":\"feeRateMinBIPS\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"feeRateMaxBIPS\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"feeCeilingSatPerKvB\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcParams.BtcConsensusParams\",\"name\":\"_params\",\"type\":\"tuple\"}],\"name\":\"setBtcConsensusParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"uint16\",\"name\":\"finalizationGraceSeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"proposerRedundancy\",\"type\":\"uint8\"},{\"internalType\":\"uint128\",\"name\":\"proposerFeeWei\",\"type\":\"uint128\"}],\"internalType\":\"structICspProposals.CspSourceSettings\",\"name\":\"_settings\",\"type\":\"tuple\"}],\"name\":\"setCspSourceSettings\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"_counterparty\",\"type\":\"bytes\"}],\"name\":\"setEscrowProfile\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint16\",\"name\":\"requiredTeeSignatures\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"thresholdBIPS\",\"type\":\"uint16\"}],\"internalType\":\"structIFdc2ProofPolicy.ProofPolicy\",\"name\":\"_policy\",\"type\":\"tuple\"}],\"name\":\"setFdc2ProofPolicy\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint16\",\"name\":\"maxDelaySeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"maxEntries\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"}],\"internalType\":\"structIFeeSchedules.FeeScheduleLimitsInput[]\",\"name\":\"_limits\",\"type\":\"tuple[]\"}],\"name\":\"setFeeScheduleLimits\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_projectId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"uint16\",\"name\":\"batchDeadlineSeconds\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"maxOutputsPerPayment\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"scoreFreeChangeOutputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"maxSweptInputs\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"minFundingConfirmations\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"anchorSpendDepth\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"feeCeilingSatPerKvB\",\"type\":\"uint32\"}],\"internalType\":\"structIBtcParams.BtcWalletParams\",\"name\":\"_params\",\"type\":\"tuple\"}],\"name\":\"setProjectBtcWalletParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_projectId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"factorBIPS\",\"type\":\"int16\"},{\"internalType\":\"uint16\",\"name\":\"delaySeconds\",\"type\":\"uint16\"}],\"internalType\":\"structFeeScheduleEntry[]\",\"name\":\"_feeSchedule\",\"type\":\"tuple[]\"}],\"name\":\"setProjectFeeSchedule\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_projectId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"_proposers\",\"type\":\"address[]\"}],\"name\":\"setProjectProposers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_url\",\"type\":\"string\"}],\"name\":\"setProposerUrl\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"bool\",\"name\":\"_custodianWallets\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"_teeWallets\",\"type\":\"bool\"}],\"name\":\"setSourceEscrowsEnabled\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_sourceIds\",\"type\":\"bytes32[]\"},{\"internalType\":\"bool\",\"name\":\"_enabled\",\"type\":\"bool\"}],\"name\":\"setSourcesEnabled\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint64\",\"name\":\"_sequencePosition\",\"type\":\"uint64\"}],\"name\":\"settle\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"switchToProductionMode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_contractNameHashes\",\"type\":\"bytes32[]\"},{\"internalType\":\"address[]\",\"name\":\"_contractAddresses\",\"type\":\"address[]\"}],\"name\":\"updateContractAddresses\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"factorBIPS\",\"type\":\"int16\"},{\"internalType\":\"uint16\",\"name\":\"delaySeconds\",\"type\":\"uint16\"}],\"internalType\":\"structFeeScheduleEntry[]\",\"name\":\"_feeSchedule\",\"type\":\"tuple[]\"}],\"name\":\"validateAndEncodeFeeSchedule\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"_encodedSchedule\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bytes\",\"name\":\"signingPolicySignatures\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"teeSignatures\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structSignature[]\",\"name\":\"cosignerSignatures\",\"type\":\"tuple[]\"}],\"internalType\":\"structIFdc2Verification.Fdc2Signatures\",\"name\":\"signatures\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"attestationType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint16\",\"name\":\"thresholdBIPS\",\"type\":\"uint16\"},{\"internalType\":\"address\",\"name\":\"proofOwner\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"cosigners\",\"type\":\"address[]\"},{\"internalType\":\"uint64\",\"name\":\"cosignersThreshold\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"timestamp\",\"type\":\"uint64\"}],\"internalType\":\"structIFdc2Hub.Fdc2ResponseHeader\",\"name\":\"header\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"opType\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"senderAddress\",\"type\":\"string\"},{\"internalType\":\"uint64\",\"name\":\"firstSequencePosition\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"count\",\"type\":\"uint64\"}],\"internalType\":\"structIWalletSettlement.RequestBody\",\"name\":\"requestBody\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"actualFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"authorisedFee\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint64\",\"name\":\"sequencePosition\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"attemptCount\",\"type\":\"uint32\"}],\"internalType\":\"structIWalletSettlement.PositionAttempts[]\",\"name\":\"multiAttemptPositions\",\"type\":\"tuple[]\"}],\"internalType\":\"structIWalletSettlement.ResponseBody\",\"name\":\"responseBody\",\"type\":\"tuple\"}],\"internalType\":\"structIWalletSettlement.Proof\",\"name\":\"_proof\",\"type\":\"tuple\"}],\"name\":\"verifyWalletSettlement\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_valid\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"accountAddress\",\"type\":\"string\"}],\"internalType\":\"structWalletAccount\",\"name\":\"_account\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"withdrawFeePool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// WalletPaymentsABI is the input ABI used to generate the binding from.
// Deprecated: Use WalletPaymentsMetaData.ABI instead.
var WalletPaymentsABI = WalletPaymentsMetaData.ABI

// WalletPayments is an auto generated Go binding around an Ethereum contract.
type WalletPayments struct {
	WalletPaymentsCaller     // Read-only binding to the contract
	WalletPaymentsTransactor // Write-only binding to the contract
	WalletPaymentsFilterer   // Log filterer for contract events
}

// WalletPaymentsCaller is an auto generated read-only Go binding around an Ethereum contract.
type WalletPaymentsCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WalletPaymentsTransactor is an auto generated write-only Go binding around an Ethereum contract.
type WalletPaymentsTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WalletPaymentsFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type WalletPaymentsFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WalletPaymentsSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type WalletPaymentsSession struct {
	Contract     *WalletPayments   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// WalletPaymentsCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type WalletPaymentsCallerSession struct {
	Contract *WalletPaymentsCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// WalletPaymentsTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type WalletPaymentsTransactorSession struct {
	Contract     *WalletPaymentsTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// WalletPaymentsRaw is an auto generated low-level Go binding around an Ethereum contract.
type WalletPaymentsRaw struct {
	Contract *WalletPayments // Generic contract binding to access the raw methods on
}

// WalletPaymentsCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type WalletPaymentsCallerRaw struct {
	Contract *WalletPaymentsCaller // Generic read-only contract binding to access the raw methods on
}

// WalletPaymentsTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type WalletPaymentsTransactorRaw struct {
	Contract *WalletPaymentsTransactor // Generic write-only contract binding to access the raw methods on
}

// NewWalletPayments creates a new instance of WalletPayments, bound to a specific deployed contract.
func NewWalletPayments(address common.Address, backend bind.ContractBackend) (*WalletPayments, error) {
	contract, err := bindWalletPayments(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &WalletPayments{WalletPaymentsCaller: WalletPaymentsCaller{contract: contract}, WalletPaymentsTransactor: WalletPaymentsTransactor{contract: contract}, WalletPaymentsFilterer: WalletPaymentsFilterer{contract: contract}}, nil
}

// NewWalletPaymentsCaller creates a new read-only instance of WalletPayments, bound to a specific deployed contract.
func NewWalletPaymentsCaller(address common.Address, caller bind.ContractCaller) (*WalletPaymentsCaller, error) {
	contract, err := bindWalletPayments(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsCaller{contract: contract}, nil
}

// NewWalletPaymentsTransactor creates a new write-only instance of WalletPayments, bound to a specific deployed contract.
func NewWalletPaymentsTransactor(address common.Address, transactor bind.ContractTransactor) (*WalletPaymentsTransactor, error) {
	contract, err := bindWalletPayments(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsTransactor{contract: contract}, nil
}

// NewWalletPaymentsFilterer creates a new log filterer instance of WalletPayments, bound to a specific deployed contract.
func NewWalletPaymentsFilterer(address common.Address, filterer bind.ContractFilterer) (*WalletPaymentsFilterer, error) {
	contract, err := bindWalletPayments(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsFilterer{contract: contract}, nil
}

// bindWalletPayments binds a generic wrapper to an already deployed contract.
func bindWalletPayments(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := WalletPaymentsMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WalletPayments *WalletPaymentsRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WalletPayments.Contract.WalletPaymentsCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WalletPayments *WalletPaymentsRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WalletPayments.Contract.WalletPaymentsTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WalletPayments *WalletPaymentsRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WalletPayments.Contract.WalletPaymentsTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WalletPayments *WalletPaymentsCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WalletPayments.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WalletPayments *WalletPaymentsTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WalletPayments.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WalletPayments *WalletPaymentsTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WalletPayments.Contract.contract.Transact(opts, method, params...)
}

// CustodianWalletManager is a free data retrieval call binding the contract method 0xbb04ccfe.
//
// Solidity: function custodianWalletManager() view returns(address)
func (_WalletPayments *WalletPaymentsCaller) CustodianWalletManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "custodianWalletManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// CustodianWalletManager is a free data retrieval call binding the contract method 0xbb04ccfe.
//
// Solidity: function custodianWalletManager() view returns(address)
func (_WalletPayments *WalletPaymentsSession) CustodianWalletManager() (common.Address, error) {
	return _WalletPayments.Contract.CustodianWalletManager(&_WalletPayments.CallOpts)
}

// CustodianWalletManager is a free data retrieval call binding the contract method 0xbb04ccfe.
//
// Solidity: function custodianWalletManager() view returns(address)
func (_WalletPayments *WalletPaymentsCallerSession) CustodianWalletManager() (common.Address, error) {
	return _WalletPayments.Contract.CustodianWalletManager(&_WalletPayments.CallOpts)
}

// FacetAddress is a free data retrieval call binding the contract method 0xcdffacc6.
//
// Solidity: function facetAddress(bytes4 _functionSelector) view returns(address facetAddress_)
func (_WalletPayments *WalletPaymentsCaller) FacetAddress(opts *bind.CallOpts, _functionSelector [4]byte) (common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "facetAddress", _functionSelector)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FacetAddress is a free data retrieval call binding the contract method 0xcdffacc6.
//
// Solidity: function facetAddress(bytes4 _functionSelector) view returns(address facetAddress_)
func (_WalletPayments *WalletPaymentsSession) FacetAddress(_functionSelector [4]byte) (common.Address, error) {
	return _WalletPayments.Contract.FacetAddress(&_WalletPayments.CallOpts, _functionSelector)
}

// FacetAddress is a free data retrieval call binding the contract method 0xcdffacc6.
//
// Solidity: function facetAddress(bytes4 _functionSelector) view returns(address facetAddress_)
func (_WalletPayments *WalletPaymentsCallerSession) FacetAddress(_functionSelector [4]byte) (common.Address, error) {
	return _WalletPayments.Contract.FacetAddress(&_WalletPayments.CallOpts, _functionSelector)
}

// FacetAddresses is a free data retrieval call binding the contract method 0x52ef6b2c.
//
// Solidity: function facetAddresses() view returns(address[] facetAddresses_)
func (_WalletPayments *WalletPaymentsCaller) FacetAddresses(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "facetAddresses")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// FacetAddresses is a free data retrieval call binding the contract method 0x52ef6b2c.
//
// Solidity: function facetAddresses() view returns(address[] facetAddresses_)
func (_WalletPayments *WalletPaymentsSession) FacetAddresses() ([]common.Address, error) {
	return _WalletPayments.Contract.FacetAddresses(&_WalletPayments.CallOpts)
}

// FacetAddresses is a free data retrieval call binding the contract method 0x52ef6b2c.
//
// Solidity: function facetAddresses() view returns(address[] facetAddresses_)
func (_WalletPayments *WalletPaymentsCallerSession) FacetAddresses() ([]common.Address, error) {
	return _WalletPayments.Contract.FacetAddresses(&_WalletPayments.CallOpts)
}

// FacetFunctionSelectors is a free data retrieval call binding the contract method 0xadfca15e.
//
// Solidity: function facetFunctionSelectors(address _facet) view returns(bytes4[] facetFunctionSelectors_)
func (_WalletPayments *WalletPaymentsCaller) FacetFunctionSelectors(opts *bind.CallOpts, _facet common.Address) ([][4]byte, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "facetFunctionSelectors", _facet)

	if err != nil {
		return *new([][4]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][4]byte)).(*[][4]byte)

	return out0, err

}

// FacetFunctionSelectors is a free data retrieval call binding the contract method 0xadfca15e.
//
// Solidity: function facetFunctionSelectors(address _facet) view returns(bytes4[] facetFunctionSelectors_)
func (_WalletPayments *WalletPaymentsSession) FacetFunctionSelectors(_facet common.Address) ([][4]byte, error) {
	return _WalletPayments.Contract.FacetFunctionSelectors(&_WalletPayments.CallOpts, _facet)
}

// FacetFunctionSelectors is a free data retrieval call binding the contract method 0xadfca15e.
//
// Solidity: function facetFunctionSelectors(address _facet) view returns(bytes4[] facetFunctionSelectors_)
func (_WalletPayments *WalletPaymentsCallerSession) FacetFunctionSelectors(_facet common.Address) ([][4]byte, error) {
	return _WalletPayments.Contract.FacetFunctionSelectors(&_WalletPayments.CallOpts, _facet)
}

// Facets is a free data retrieval call binding the contract method 0x7a0ed627.
//
// Solidity: function facets() view returns((address,bytes4[])[] facets_)
func (_WalletPayments *WalletPaymentsCaller) Facets(opts *bind.CallOpts) ([]IDiamondLoupeFacet, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "facets")

	if err != nil {
		return *new([]IDiamondLoupeFacet), err
	}

	out0 := *abi.ConvertType(out[0], new([]IDiamondLoupeFacet)).(*[]IDiamondLoupeFacet)

	return out0, err

}

// Facets is a free data retrieval call binding the contract method 0x7a0ed627.
//
// Solidity: function facets() view returns((address,bytes4[])[] facets_)
func (_WalletPayments *WalletPaymentsSession) Facets() ([]IDiamondLoupeFacet, error) {
	return _WalletPayments.Contract.Facets(&_WalletPayments.CallOpts)
}

// Facets is a free data retrieval call binding the contract method 0x7a0ed627.
//
// Solidity: function facets() view returns((address,bytes4[])[] facets_)
func (_WalletPayments *WalletPaymentsCallerSession) Facets() ([]IDiamondLoupeFacet, error) {
	return _WalletPayments.Contract.Facets(&_WalletPayments.CallOpts)
}

// Fdc2Hub is a free data retrieval call binding the contract method 0xa7566ff3.
//
// Solidity: function fdc2Hub() view returns(address)
func (_WalletPayments *WalletPaymentsCaller) Fdc2Hub(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "fdc2Hub")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Fdc2Hub is a free data retrieval call binding the contract method 0xa7566ff3.
//
// Solidity: function fdc2Hub() view returns(address)
func (_WalletPayments *WalletPaymentsSession) Fdc2Hub() (common.Address, error) {
	return _WalletPayments.Contract.Fdc2Hub(&_WalletPayments.CallOpts)
}

// Fdc2Hub is a free data retrieval call binding the contract method 0xa7566ff3.
//
// Solidity: function fdc2Hub() view returns(address)
func (_WalletPayments *WalletPaymentsCallerSession) Fdc2Hub() (common.Address, error) {
	return _WalletPayments.Contract.Fdc2Hub(&_WalletPayments.CallOpts)
}

// Fdc2RequestFeeConfigurations is a free data retrieval call binding the contract method 0x285434a2.
//
// Solidity: function fdc2RequestFeeConfigurations() view returns(address)
func (_WalletPayments *WalletPaymentsCaller) Fdc2RequestFeeConfigurations(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "fdc2RequestFeeConfigurations")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Fdc2RequestFeeConfigurations is a free data retrieval call binding the contract method 0x285434a2.
//
// Solidity: function fdc2RequestFeeConfigurations() view returns(address)
func (_WalletPayments *WalletPaymentsSession) Fdc2RequestFeeConfigurations() (common.Address, error) {
	return _WalletPayments.Contract.Fdc2RequestFeeConfigurations(&_WalletPayments.CallOpts)
}

// Fdc2RequestFeeConfigurations is a free data retrieval call binding the contract method 0x285434a2.
//
// Solidity: function fdc2RequestFeeConfigurations() view returns(address)
func (_WalletPayments *WalletPaymentsCallerSession) Fdc2RequestFeeConfigurations() (common.Address, error) {
	return _WalletPayments.Contract.Fdc2RequestFeeConfigurations(&_WalletPayments.CallOpts)
}

// Fdc2Verification is a free data retrieval call binding the contract method 0xbf2e9839.
//
// Solidity: function fdc2Verification() view returns(address)
func (_WalletPayments *WalletPaymentsCaller) Fdc2Verification(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "fdc2Verification")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Fdc2Verification is a free data retrieval call binding the contract method 0xbf2e9839.
//
// Solidity: function fdc2Verification() view returns(address)
func (_WalletPayments *WalletPaymentsSession) Fdc2Verification() (common.Address, error) {
	return _WalletPayments.Contract.Fdc2Verification(&_WalletPayments.CallOpts)
}

// Fdc2Verification is a free data retrieval call binding the contract method 0xbf2e9839.
//
// Solidity: function fdc2Verification() view returns(address)
func (_WalletPayments *WalletPaymentsCallerSession) Fdc2Verification() (common.Address, error) {
	return _WalletPayments.Contract.Fdc2Verification(&_WalletPayments.CallOpts)
}

// FlareSystemsManager is a free data retrieval call binding the contract method 0xfaae7fc9.
//
// Solidity: function flareSystemsManager() view returns(address)
func (_WalletPayments *WalletPaymentsCaller) FlareSystemsManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "flareSystemsManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FlareSystemsManager is a free data retrieval call binding the contract method 0xfaae7fc9.
//
// Solidity: function flareSystemsManager() view returns(address)
func (_WalletPayments *WalletPaymentsSession) FlareSystemsManager() (common.Address, error) {
	return _WalletPayments.Contract.FlareSystemsManager(&_WalletPayments.CallOpts)
}

// FlareSystemsManager is a free data retrieval call binding the contract method 0xfaae7fc9.
//
// Solidity: function flareSystemsManager() view returns(address)
func (_WalletPayments *WalletPaymentsCallerSession) FlareSystemsManager() (common.Address, error) {
	return _WalletPayments.Contract.FlareSystemsManager(&_WalletPayments.CallOpts)
}

// FlareTeeManager is a free data retrieval call binding the contract method 0x453f7ab4.
//
// Solidity: function flareTeeManager() view returns(address)
func (_WalletPayments *WalletPaymentsCaller) FlareTeeManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "flareTeeManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FlareTeeManager is a free data retrieval call binding the contract method 0x453f7ab4.
//
// Solidity: function flareTeeManager() view returns(address)
func (_WalletPayments *WalletPaymentsSession) FlareTeeManager() (common.Address, error) {
	return _WalletPayments.Contract.FlareTeeManager(&_WalletPayments.CallOpts)
}

// FlareTeeManager is a free data retrieval call binding the contract method 0x453f7ab4.
//
// Solidity: function flareTeeManager() view returns(address)
func (_WalletPayments *WalletPaymentsCallerSession) FlareTeeManager() (common.Address, error) {
	return _WalletPayments.Contract.FlareTeeManager(&_WalletPayments.CallOpts)
}

// GetAccountBtcWalletParams is a free data retrieval call binding the contract method 0x32b4af53.
//
// Solidity: function getAccountBtcWalletParams((bytes32,string) _account) view returns((uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) _params)
func (_WalletPayments *WalletPaymentsCaller) GetAccountBtcWalletParams(opts *bind.CallOpts, _account WalletAccount) (IBtcParamsBtcWalletParams, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getAccountBtcWalletParams", _account)

	if err != nil {
		return *new(IBtcParamsBtcWalletParams), err
	}

	out0 := *abi.ConvertType(out[0], new(IBtcParamsBtcWalletParams)).(*IBtcParamsBtcWalletParams)

	return out0, err

}

// GetAccountBtcWalletParams is a free data retrieval call binding the contract method 0x32b4af53.
//
// Solidity: function getAccountBtcWalletParams((bytes32,string) _account) view returns((uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) _params)
func (_WalletPayments *WalletPaymentsSession) GetAccountBtcWalletParams(_account WalletAccount) (IBtcParamsBtcWalletParams, error) {
	return _WalletPayments.Contract.GetAccountBtcWalletParams(&_WalletPayments.CallOpts, _account)
}

// GetAccountBtcWalletParams is a free data retrieval call binding the contract method 0x32b4af53.
//
// Solidity: function getAccountBtcWalletParams((bytes32,string) _account) view returns((uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) _params)
func (_WalletPayments *WalletPaymentsCallerSession) GetAccountBtcWalletParams(_account WalletAccount) (IBtcParamsBtcWalletParams, error) {
	return _WalletPayments.Contract.GetAccountBtcWalletParams(&_WalletPayments.CallOpts, _account)
}

// GetAccountFeeSchedule is a free data retrieval call binding the contract method 0x3c9e0c3f.
//
// Solidity: function getAccountFeeSchedule((bytes32,string) _account) view returns((int16,uint16)[] _feeSchedule)
func (_WalletPayments *WalletPaymentsCaller) GetAccountFeeSchedule(opts *bind.CallOpts, _account WalletAccount) ([]FeeScheduleEntry, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getAccountFeeSchedule", _account)

	if err != nil {
		return *new([]FeeScheduleEntry), err
	}

	out0 := *abi.ConvertType(out[0], new([]FeeScheduleEntry)).(*[]FeeScheduleEntry)

	return out0, err

}

// GetAccountFeeSchedule is a free data retrieval call binding the contract method 0x3c9e0c3f.
//
// Solidity: function getAccountFeeSchedule((bytes32,string) _account) view returns((int16,uint16)[] _feeSchedule)
func (_WalletPayments *WalletPaymentsSession) GetAccountFeeSchedule(_account WalletAccount) ([]FeeScheduleEntry, error) {
	return _WalletPayments.Contract.GetAccountFeeSchedule(&_WalletPayments.CallOpts, _account)
}

// GetAccountFeeSchedule is a free data retrieval call binding the contract method 0x3c9e0c3f.
//
// Solidity: function getAccountFeeSchedule((bytes32,string) _account) view returns((int16,uint16)[] _feeSchedule)
func (_WalletPayments *WalletPaymentsCallerSession) GetAccountFeeSchedule(_account WalletAccount) ([]FeeScheduleEntry, error) {
	return _WalletPayments.Contract.GetAccountFeeSchedule(&_WalletPayments.CallOpts, _account)
}

// GetAccountIndex is a free data retrieval call binding the contract method 0x92865318.
//
// Solidity: function getAccountIndex((bytes32,string) _account) view returns(uint32 _accountIndex)
func (_WalletPayments *WalletPaymentsCaller) GetAccountIndex(opts *bind.CallOpts, _account WalletAccount) (uint32, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getAccountIndex", _account)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// GetAccountIndex is a free data retrieval call binding the contract method 0x92865318.
//
// Solidity: function getAccountIndex((bytes32,string) _account) view returns(uint32 _accountIndex)
func (_WalletPayments *WalletPaymentsSession) GetAccountIndex(_account WalletAccount) (uint32, error) {
	return _WalletPayments.Contract.GetAccountIndex(&_WalletPayments.CallOpts, _account)
}

// GetAccountIndex is a free data retrieval call binding the contract method 0x92865318.
//
// Solidity: function getAccountIndex((bytes32,string) _account) view returns(uint32 _accountIndex)
func (_WalletPayments *WalletPaymentsCallerSession) GetAccountIndex(_account WalletAccount) (uint32, error) {
	return _WalletPayments.Contract.GetAccountIndex(&_WalletPayments.CallOpts, _account)
}

// GetAccountProposers is a free data retrieval call binding the contract method 0x9438ac6b.
//
// Solidity: function getAccountProposers((bytes32,string) _account) view returns(address[] _proposers)
func (_WalletPayments *WalletPaymentsCaller) GetAccountProposers(opts *bind.CallOpts, _account WalletAccount) ([]common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getAccountProposers", _account)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetAccountProposers is a free data retrieval call binding the contract method 0x9438ac6b.
//
// Solidity: function getAccountProposers((bytes32,string) _account) view returns(address[] _proposers)
func (_WalletPayments *WalletPaymentsSession) GetAccountProposers(_account WalletAccount) ([]common.Address, error) {
	return _WalletPayments.Contract.GetAccountProposers(&_WalletPayments.CallOpts, _account)
}

// GetAccountProposers is a free data retrieval call binding the contract method 0x9438ac6b.
//
// Solidity: function getAccountProposers((bytes32,string) _account) view returns(address[] _proposers)
func (_WalletPayments *WalletPaymentsCallerSession) GetAccountProposers(_account WalletAccount) ([]common.Address, error) {
	return _WalletPayments.Contract.GetAccountProposers(&_WalletPayments.CallOpts, _account)
}

// GetAccountPublicKeys is a free data retrieval call binding the contract method 0x526eb320.
//
// Solidity: function getAccountPublicKeys((bytes32,string) _account) view returns(uint64 _threshold, bytes[] _publicKeys)
func (_WalletPayments *WalletPaymentsCaller) GetAccountPublicKeys(opts *bind.CallOpts, _account WalletAccount) (struct {
	Threshold  uint64
	PublicKeys [][]byte
}, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getAccountPublicKeys", _account)

	outstruct := new(struct {
		Threshold  uint64
		PublicKeys [][]byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Threshold = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.PublicKeys = *abi.ConvertType(out[1], new([][]byte)).(*[][]byte)

	return *outstruct, err

}

// GetAccountPublicKeys is a free data retrieval call binding the contract method 0x526eb320.
//
// Solidity: function getAccountPublicKeys((bytes32,string) _account) view returns(uint64 _threshold, bytes[] _publicKeys)
func (_WalletPayments *WalletPaymentsSession) GetAccountPublicKeys(_account WalletAccount) (struct {
	Threshold  uint64
	PublicKeys [][]byte
}, error) {
	return _WalletPayments.Contract.GetAccountPublicKeys(&_WalletPayments.CallOpts, _account)
}

// GetAccountPublicKeys is a free data retrieval call binding the contract method 0x526eb320.
//
// Solidity: function getAccountPublicKeys((bytes32,string) _account) view returns(uint64 _threshold, bytes[] _publicKeys)
func (_WalletPayments *WalletPaymentsCallerSession) GetAccountPublicKeys(_account WalletAccount) (struct {
	Threshold  uint64
	PublicKeys [][]byte
}, error) {
	return _WalletPayments.Contract.GetAccountPublicKeys(&_WalletPayments.CallOpts, _account)
}

// GetAccountRegistrationBlock is a free data retrieval call binding the contract method 0x6206b616.
//
// Solidity: function getAccountRegistrationBlock((bytes32,string) _account) view returns(uint64 _registrationBlock)
func (_WalletPayments *WalletPaymentsCaller) GetAccountRegistrationBlock(opts *bind.CallOpts, _account WalletAccount) (uint64, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getAccountRegistrationBlock", _account)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetAccountRegistrationBlock is a free data retrieval call binding the contract method 0x6206b616.
//
// Solidity: function getAccountRegistrationBlock((bytes32,string) _account) view returns(uint64 _registrationBlock)
func (_WalletPayments *WalletPaymentsSession) GetAccountRegistrationBlock(_account WalletAccount) (uint64, error) {
	return _WalletPayments.Contract.GetAccountRegistrationBlock(&_WalletPayments.CallOpts, _account)
}

// GetAccountRegistrationBlock is a free data retrieval call binding the contract method 0x6206b616.
//
// Solidity: function getAccountRegistrationBlock((bytes32,string) _account) view returns(uint64 _registrationBlock)
func (_WalletPayments *WalletPaymentsCallerSession) GetAccountRegistrationBlock(_account WalletAccount) (uint64, error) {
	return _WalletPayments.Contract.GetAccountRegistrationBlock(&_WalletPayments.CallOpts, _account)
}

// GetAddressUpdater is a free data retrieval call binding the contract method 0x5267a15d.
//
// Solidity: function getAddressUpdater() view returns(address)
func (_WalletPayments *WalletPaymentsCaller) GetAddressUpdater(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getAddressUpdater")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAddressUpdater is a free data retrieval call binding the contract method 0x5267a15d.
//
// Solidity: function getAddressUpdater() view returns(address)
func (_WalletPayments *WalletPaymentsSession) GetAddressUpdater() (common.Address, error) {
	return _WalletPayments.Contract.GetAddressUpdater(&_WalletPayments.CallOpts)
}

// GetAddressUpdater is a free data retrieval call binding the contract method 0x5267a15d.
//
// Solidity: function getAddressUpdater() view returns(address)
func (_WalletPayments *WalletPaymentsCallerSession) GetAddressUpdater() (common.Address, error) {
	return _WalletPayments.Contract.GetAddressUpdater(&_WalletPayments.CallOpts)
}

// GetAnchor is a free data retrieval call binding the contract method 0x207e9d61.
//
// Solidity: function getAnchor((bytes32,string) _account, uint32 _anchorIndex) view returns((bytes32,uint32,uint64) _anchor)
func (_WalletPayments *WalletPaymentsCaller) GetAnchor(opts *bind.CallOpts, _account WalletAccount, _anchorIndex uint32) (IBtcAccountsBtcAnchor, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getAnchor", _account, _anchorIndex)

	if err != nil {
		return *new(IBtcAccountsBtcAnchor), err
	}

	out0 := *abi.ConvertType(out[0], new(IBtcAccountsBtcAnchor)).(*IBtcAccountsBtcAnchor)

	return out0, err

}

// GetAnchor is a free data retrieval call binding the contract method 0x207e9d61.
//
// Solidity: function getAnchor((bytes32,string) _account, uint32 _anchorIndex) view returns((bytes32,uint32,uint64) _anchor)
func (_WalletPayments *WalletPaymentsSession) GetAnchor(_account WalletAccount, _anchorIndex uint32) (IBtcAccountsBtcAnchor, error) {
	return _WalletPayments.Contract.GetAnchor(&_WalletPayments.CallOpts, _account, _anchorIndex)
}

// GetAnchor is a free data retrieval call binding the contract method 0x207e9d61.
//
// Solidity: function getAnchor((bytes32,string) _account, uint32 _anchorIndex) view returns((bytes32,uint32,uint64) _anchor)
func (_WalletPayments *WalletPaymentsCallerSession) GetAnchor(_account WalletAccount, _anchorIndex uint32) (IBtcAccountsBtcAnchor, error) {
	return _WalletPayments.Contract.GetAnchor(&_WalletPayments.CallOpts, _account, _anchorIndex)
}

// GetAnchorCount is a free data retrieval call binding the contract method 0x00dc90fd.
//
// Solidity: function getAnchorCount((bytes32,string) _account) view returns(uint32 _anchorCount)
func (_WalletPayments *WalletPaymentsCaller) GetAnchorCount(opts *bind.CallOpts, _account WalletAccount) (uint32, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getAnchorCount", _account)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// GetAnchorCount is a free data retrieval call binding the contract method 0x00dc90fd.
//
// Solidity: function getAnchorCount((bytes32,string) _account) view returns(uint32 _anchorCount)
func (_WalletPayments *WalletPaymentsSession) GetAnchorCount(_account WalletAccount) (uint32, error) {
	return _WalletPayments.Contract.GetAnchorCount(&_WalletPayments.CallOpts, _account)
}

// GetAnchorCount is a free data retrieval call binding the contract method 0x00dc90fd.
//
// Solidity: function getAnchorCount((bytes32,string) _account) view returns(uint32 _anchorCount)
func (_WalletPayments *WalletPaymentsCallerSession) GetAnchorCount(_account WalletAccount) (uint32, error) {
	return _WalletPayments.Contract.GetAnchorCount(&_WalletPayments.CallOpts, _account)
}

// GetAttemptCount is a free data retrieval call binding the contract method 0xd3b7dcc4.
//
// Solidity: function getAttemptCount((bytes32,string) _account, uint64 _sequencePosition) view returns(uint256 _attemptCount)
func (_WalletPayments *WalletPaymentsCaller) GetAttemptCount(opts *bind.CallOpts, _account WalletAccount, _sequencePosition uint64) (*big.Int, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getAttemptCount", _account, _sequencePosition)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAttemptCount is a free data retrieval call binding the contract method 0xd3b7dcc4.
//
// Solidity: function getAttemptCount((bytes32,string) _account, uint64 _sequencePosition) view returns(uint256 _attemptCount)
func (_WalletPayments *WalletPaymentsSession) GetAttemptCount(_account WalletAccount, _sequencePosition uint64) (*big.Int, error) {
	return _WalletPayments.Contract.GetAttemptCount(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetAttemptCount is a free data retrieval call binding the contract method 0xd3b7dcc4.
//
// Solidity: function getAttemptCount((bytes32,string) _account, uint64 _sequencePosition) view returns(uint256 _attemptCount)
func (_WalletPayments *WalletPaymentsCallerSession) GetAttemptCount(_account WalletAccount, _sequencePosition uint64) (*big.Int, error) {
	return _WalletPayments.Contract.GetAttemptCount(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetAttempts is a free data retrieval call binding the contract method 0xde93b092.
//
// Solidity: function getAttempts((bytes32,string) _account, uint64 _sequencePosition) view returns((bytes32,bytes32,address,uint64,uint128)[] _attempts)
func (_WalletPayments *WalletPaymentsCaller) GetAttempts(opts *bind.CallOpts, _account WalletAccount, _sequencePosition uint64) ([]ICspInstructionsAttempt, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getAttempts", _account, _sequencePosition)

	if err != nil {
		return *new([]ICspInstructionsAttempt), err
	}

	out0 := *abi.ConvertType(out[0], new([]ICspInstructionsAttempt)).(*[]ICspInstructionsAttempt)

	return out0, err

}

// GetAttempts is a free data retrieval call binding the contract method 0xde93b092.
//
// Solidity: function getAttempts((bytes32,string) _account, uint64 _sequencePosition) view returns((bytes32,bytes32,address,uint64,uint128)[] _attempts)
func (_WalletPayments *WalletPaymentsSession) GetAttempts(_account WalletAccount, _sequencePosition uint64) ([]ICspInstructionsAttempt, error) {
	return _WalletPayments.Contract.GetAttempts(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetAttempts is a free data retrieval call binding the contract method 0xde93b092.
//
// Solidity: function getAttempts((bytes32,string) _account, uint64 _sequencePosition) view returns((bytes32,bytes32,address,uint64,uint128)[] _attempts)
func (_WalletPayments *WalletPaymentsCallerSession) GetAttempts(_account WalletAccount, _sequencePosition uint64) ([]ICspInstructionsAttempt, error) {
	return _WalletPayments.Contract.GetAttempts(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetAuthorisedFee is a free data retrieval call binding the contract method 0x739e3bcf.
//
// Solidity: function getAuthorisedFee((bytes32,string) _account, uint64 _sequencePosition) view returns(uint256 _authorisedFee)
func (_WalletPayments *WalletPaymentsCaller) GetAuthorisedFee(opts *bind.CallOpts, _account WalletAccount, _sequencePosition uint64) (*big.Int, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getAuthorisedFee", _account, _sequencePosition)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAuthorisedFee is a free data retrieval call binding the contract method 0x739e3bcf.
//
// Solidity: function getAuthorisedFee((bytes32,string) _account, uint64 _sequencePosition) view returns(uint256 _authorisedFee)
func (_WalletPayments *WalletPaymentsSession) GetAuthorisedFee(_account WalletAccount, _sequencePosition uint64) (*big.Int, error) {
	return _WalletPayments.Contract.GetAuthorisedFee(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetAuthorisedFee is a free data retrieval call binding the contract method 0x739e3bcf.
//
// Solidity: function getAuthorisedFee((bytes32,string) _account, uint64 _sequencePosition) view returns(uint256 _authorisedFee)
func (_WalletPayments *WalletPaymentsCallerSession) GetAuthorisedFee(_account WalletAccount, _sequencePosition uint64) (*big.Int, error) {
	return _WalletPayments.Contract.GetAuthorisedFee(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetAuthorizationAddress is a free data retrieval call binding the contract method 0x410642e0.
//
// Solidity: function getAuthorizationAddress((bytes32,string) _account) view returns(address _authorizationAddress)
func (_WalletPayments *WalletPaymentsCaller) GetAuthorizationAddress(opts *bind.CallOpts, _account WalletAccount) (common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getAuthorizationAddress", _account)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAuthorizationAddress is a free data retrieval call binding the contract method 0x410642e0.
//
// Solidity: function getAuthorizationAddress((bytes32,string) _account) view returns(address _authorizationAddress)
func (_WalletPayments *WalletPaymentsSession) GetAuthorizationAddress(_account WalletAccount) (common.Address, error) {
	return _WalletPayments.Contract.GetAuthorizationAddress(&_WalletPayments.CallOpts, _account)
}

// GetAuthorizationAddress is a free data retrieval call binding the contract method 0x410642e0.
//
// Solidity: function getAuthorizationAddress((bytes32,string) _account) view returns(address _authorizationAddress)
func (_WalletPayments *WalletPaymentsCallerSession) GetAuthorizationAddress(_account WalletAccount) (common.Address, error) {
	return _WalletPayments.Contract.GetAuthorizationAddress(&_WalletPayments.CallOpts, _account)
}

// GetBtcAttemptCommitments is a free data retrieval call binding the contract method 0x3abce1e5.
//
// Solidity: function getBtcAttemptCommitments((bytes32,string) _account, uint64 _sequencePosition) view returns((bytes32,bytes32,uint32)[] _commitments)
func (_WalletPayments *WalletPaymentsCaller) GetBtcAttemptCommitments(opts *bind.CallOpts, _account WalletAccount, _sequencePosition uint64) ([]IBtcAccountsBtcAttemptCommitment, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getBtcAttemptCommitments", _account, _sequencePosition)

	if err != nil {
		return *new([]IBtcAccountsBtcAttemptCommitment), err
	}

	out0 := *abi.ConvertType(out[0], new([]IBtcAccountsBtcAttemptCommitment)).(*[]IBtcAccountsBtcAttemptCommitment)

	return out0, err

}

// GetBtcAttemptCommitments is a free data retrieval call binding the contract method 0x3abce1e5.
//
// Solidity: function getBtcAttemptCommitments((bytes32,string) _account, uint64 _sequencePosition) view returns((bytes32,bytes32,uint32)[] _commitments)
func (_WalletPayments *WalletPaymentsSession) GetBtcAttemptCommitments(_account WalletAccount, _sequencePosition uint64) ([]IBtcAccountsBtcAttemptCommitment, error) {
	return _WalletPayments.Contract.GetBtcAttemptCommitments(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetBtcAttemptCommitments is a free data retrieval call binding the contract method 0x3abce1e5.
//
// Solidity: function getBtcAttemptCommitments((bytes32,string) _account, uint64 _sequencePosition) view returns((bytes32,bytes32,uint32)[] _commitments)
func (_WalletPayments *WalletPaymentsCallerSession) GetBtcAttemptCommitments(_account WalletAccount, _sequencePosition uint64) ([]IBtcAccountsBtcAttemptCommitment, error) {
	return _WalletPayments.Contract.GetBtcAttemptCommitments(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetBtcAttempts is a free data retrieval call binding the contract method 0x94d7a05b.
//
// Solidity: function getBtcAttempts((bytes32,string) _account, uint64 _sequencePosition) view returns((bytes32,bytes32,address,uint64,uint128)[] _attempts, (bytes32,bytes32,uint32)[] _commitments)
func (_WalletPayments *WalletPaymentsCaller) GetBtcAttempts(opts *bind.CallOpts, _account WalletAccount, _sequencePosition uint64) (struct {
	Attempts    []ICspInstructionsAttempt
	Commitments []IBtcAccountsBtcAttemptCommitment
}, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getBtcAttempts", _account, _sequencePosition)

	outstruct := new(struct {
		Attempts    []ICspInstructionsAttempt
		Commitments []IBtcAccountsBtcAttemptCommitment
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Attempts = *abi.ConvertType(out[0], new([]ICspInstructionsAttempt)).(*[]ICspInstructionsAttempt)
	outstruct.Commitments = *abi.ConvertType(out[1], new([]IBtcAccountsBtcAttemptCommitment)).(*[]IBtcAccountsBtcAttemptCommitment)

	return *outstruct, err

}

// GetBtcAttempts is a free data retrieval call binding the contract method 0x94d7a05b.
//
// Solidity: function getBtcAttempts((bytes32,string) _account, uint64 _sequencePosition) view returns((bytes32,bytes32,address,uint64,uint128)[] _attempts, (bytes32,bytes32,uint32)[] _commitments)
func (_WalletPayments *WalletPaymentsSession) GetBtcAttempts(_account WalletAccount, _sequencePosition uint64) (struct {
	Attempts    []ICspInstructionsAttempt
	Commitments []IBtcAccountsBtcAttemptCommitment
}, error) {
	return _WalletPayments.Contract.GetBtcAttempts(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetBtcAttempts is a free data retrieval call binding the contract method 0x94d7a05b.
//
// Solidity: function getBtcAttempts((bytes32,string) _account, uint64 _sequencePosition) view returns((bytes32,bytes32,address,uint64,uint128)[] _attempts, (bytes32,bytes32,uint32)[] _commitments)
func (_WalletPayments *WalletPaymentsCallerSession) GetBtcAttempts(_account WalletAccount, _sequencePosition uint64) (struct {
	Attempts    []ICspInstructionsAttempt
	Commitments []IBtcAccountsBtcAttemptCommitment
}, error) {
	return _WalletPayments.Contract.GetBtcAttempts(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetBtcBlockReference is a free data retrieval call binding the contract method 0x682d4d6d.
//
// Solidity: function getBtcBlockReference(bytes32 _sourceId) view returns((bytes32,uint32,uint64,uint64) _blockReference, uint64 _attestedAt)
func (_WalletPayments *WalletPaymentsCaller) GetBtcBlockReference(opts *bind.CallOpts, _sourceId [32]byte) (struct {
	BlockReference IBtcParamsBtcBlockReference
	AttestedAt     uint64
}, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getBtcBlockReference", _sourceId)

	outstruct := new(struct {
		BlockReference IBtcParamsBtcBlockReference
		AttestedAt     uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.BlockReference = *abi.ConvertType(out[0], new(IBtcParamsBtcBlockReference)).(*IBtcParamsBtcBlockReference)
	outstruct.AttestedAt = *abi.ConvertType(out[1], new(uint64)).(*uint64)

	return *outstruct, err

}

// GetBtcBlockReference is a free data retrieval call binding the contract method 0x682d4d6d.
//
// Solidity: function getBtcBlockReference(bytes32 _sourceId) view returns((bytes32,uint32,uint64,uint64) _blockReference, uint64 _attestedAt)
func (_WalletPayments *WalletPaymentsSession) GetBtcBlockReference(_sourceId [32]byte) (struct {
	BlockReference IBtcParamsBtcBlockReference
	AttestedAt     uint64
}, error) {
	return _WalletPayments.Contract.GetBtcBlockReference(&_WalletPayments.CallOpts, _sourceId)
}

// GetBtcBlockReference is a free data retrieval call binding the contract method 0x682d4d6d.
//
// Solidity: function getBtcBlockReference(bytes32 _sourceId) view returns((bytes32,uint32,uint64,uint64) _blockReference, uint64 _attestedAt)
func (_WalletPayments *WalletPaymentsCallerSession) GetBtcBlockReference(_sourceId [32]byte) (struct {
	BlockReference IBtcParamsBtcBlockReference
	AttestedAt     uint64
}, error) {
	return _WalletPayments.Contract.GetBtcBlockReference(&_WalletPayments.CallOpts, _sourceId)
}

// GetBtcConsensusParams is a free data retrieval call binding the contract method 0x62eae977.
//
// Solidity: function getBtcConsensusParams(bytes32 _sourceId) view returns((uint8,uint32,uint16,uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint32,uint16,uint8,uint16,uint16,uint32) _params)
func (_WalletPayments *WalletPaymentsCaller) GetBtcConsensusParams(opts *bind.CallOpts, _sourceId [32]byte) (IBtcParamsBtcConsensusParams, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getBtcConsensusParams", _sourceId)

	if err != nil {
		return *new(IBtcParamsBtcConsensusParams), err
	}

	out0 := *abi.ConvertType(out[0], new(IBtcParamsBtcConsensusParams)).(*IBtcParamsBtcConsensusParams)

	return out0, err

}

// GetBtcConsensusParams is a free data retrieval call binding the contract method 0x62eae977.
//
// Solidity: function getBtcConsensusParams(bytes32 _sourceId) view returns((uint8,uint32,uint16,uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint32,uint16,uint8,uint16,uint16,uint32) _params)
func (_WalletPayments *WalletPaymentsSession) GetBtcConsensusParams(_sourceId [32]byte) (IBtcParamsBtcConsensusParams, error) {
	return _WalletPayments.Contract.GetBtcConsensusParams(&_WalletPayments.CallOpts, _sourceId)
}

// GetBtcConsensusParams is a free data retrieval call binding the contract method 0x62eae977.
//
// Solidity: function getBtcConsensusParams(bytes32 _sourceId) view returns((uint8,uint32,uint16,uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint32,uint16,uint8,uint16,uint16,uint32) _params)
func (_WalletPayments *WalletPaymentsCallerSession) GetBtcConsensusParams(_sourceId [32]byte) (IBtcParamsBtcConsensusParams, error) {
	return _WalletPayments.Contract.GetBtcConsensusParams(&_WalletPayments.CallOpts, _sourceId)
}

// GetBtcEligibleState is a free data retrieval call binding the contract method 0x40fb7c4a.
//
// Solidity: function getBtcEligibleState((bytes32,string) _account) view returns((uint64,uint32,uint64) _eligible, (uint8,uint32,uint64,uint64,uint64,bool,bool,bool) _instruction, (bytes32,bytes32,address,uint64,uint128)[] _attempts, (bytes32,bytes32,uint32)[] _commitments, uint64 _nonce, uint256 _feeLimit)
func (_WalletPayments *WalletPaymentsCaller) GetBtcEligibleState(opts *bind.CallOpts, _account WalletAccount) (struct {
	Eligible    ICspInstructionsEligible
	Instruction ICspInstructionsInstructionRecord
	Attempts    []ICspInstructionsAttempt
	Commitments []IBtcAccountsBtcAttemptCommitment
	Nonce       uint64
	FeeLimit    *big.Int
}, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getBtcEligibleState", _account)

	outstruct := new(struct {
		Eligible    ICspInstructionsEligible
		Instruction ICspInstructionsInstructionRecord
		Attempts    []ICspInstructionsAttempt
		Commitments []IBtcAccountsBtcAttemptCommitment
		Nonce       uint64
		FeeLimit    *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Eligible = *abi.ConvertType(out[0], new(ICspInstructionsEligible)).(*ICspInstructionsEligible)
	outstruct.Instruction = *abi.ConvertType(out[1], new(ICspInstructionsInstructionRecord)).(*ICspInstructionsInstructionRecord)
	outstruct.Attempts = *abi.ConvertType(out[2], new([]ICspInstructionsAttempt)).(*[]ICspInstructionsAttempt)
	outstruct.Commitments = *abi.ConvertType(out[3], new([]IBtcAccountsBtcAttemptCommitment)).(*[]IBtcAccountsBtcAttemptCommitment)
	outstruct.Nonce = *abi.ConvertType(out[4], new(uint64)).(*uint64)
	outstruct.FeeLimit = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetBtcEligibleState is a free data retrieval call binding the contract method 0x40fb7c4a.
//
// Solidity: function getBtcEligibleState((bytes32,string) _account) view returns((uint64,uint32,uint64) _eligible, (uint8,uint32,uint64,uint64,uint64,bool,bool,bool) _instruction, (bytes32,bytes32,address,uint64,uint128)[] _attempts, (bytes32,bytes32,uint32)[] _commitments, uint64 _nonce, uint256 _feeLimit)
func (_WalletPayments *WalletPaymentsSession) GetBtcEligibleState(_account WalletAccount) (struct {
	Eligible    ICspInstructionsEligible
	Instruction ICspInstructionsInstructionRecord
	Attempts    []ICspInstructionsAttempt
	Commitments []IBtcAccountsBtcAttemptCommitment
	Nonce       uint64
	FeeLimit    *big.Int
}, error) {
	return _WalletPayments.Contract.GetBtcEligibleState(&_WalletPayments.CallOpts, _account)
}

// GetBtcEligibleState is a free data retrieval call binding the contract method 0x40fb7c4a.
//
// Solidity: function getBtcEligibleState((bytes32,string) _account) view returns((uint64,uint32,uint64) _eligible, (uint8,uint32,uint64,uint64,uint64,bool,bool,bool) _instruction, (bytes32,bytes32,address,uint64,uint128)[] _attempts, (bytes32,bytes32,uint32)[] _commitments, uint64 _nonce, uint256 _feeLimit)
func (_WalletPayments *WalletPaymentsCallerSession) GetBtcEligibleState(_account WalletAccount) (struct {
	Eligible    ICspInstructionsEligible
	Instruction ICspInstructionsInstructionRecord
	Attempts    []ICspInstructionsAttempt
	Commitments []IBtcAccountsBtcAttemptCommitment
	Nonce       uint64
	FeeLimit    *big.Int
}, error) {
	return _WalletPayments.Contract.GetBtcEligibleState(&_WalletPayments.CallOpts, _account)
}

// GetBtcEscrowTerms is a free data retrieval call binding the contract method 0x4557c259.
//
// Solidity: function getBtcEscrowTerms((bytes32,string) _account, uint64 _sequencePosition) view returns((bytes32,uint64,uint64,bytes) _terms)
func (_WalletPayments *WalletPaymentsCaller) GetBtcEscrowTerms(opts *bind.CallOpts, _account WalletAccount, _sequencePosition uint64) (IBtcEscrowsBtcEscrowTerms, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getBtcEscrowTerms", _account, _sequencePosition)

	if err != nil {
		return *new(IBtcEscrowsBtcEscrowTerms), err
	}

	out0 := *abi.ConvertType(out[0], new(IBtcEscrowsBtcEscrowTerms)).(*IBtcEscrowsBtcEscrowTerms)

	return out0, err

}

// GetBtcEscrowTerms is a free data retrieval call binding the contract method 0x4557c259.
//
// Solidity: function getBtcEscrowTerms((bytes32,string) _account, uint64 _sequencePosition) view returns((bytes32,uint64,uint64,bytes) _terms)
func (_WalletPayments *WalletPaymentsSession) GetBtcEscrowTerms(_account WalletAccount, _sequencePosition uint64) (IBtcEscrowsBtcEscrowTerms, error) {
	return _WalletPayments.Contract.GetBtcEscrowTerms(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetBtcEscrowTerms is a free data retrieval call binding the contract method 0x4557c259.
//
// Solidity: function getBtcEscrowTerms((bytes32,string) _account, uint64 _sequencePosition) view returns((bytes32,uint64,uint64,bytes) _terms)
func (_WalletPayments *WalletPaymentsCallerSession) GetBtcEscrowTerms(_account WalletAccount, _sequencePosition uint64) (IBtcEscrowsBtcEscrowTerms, error) {
	return _WalletPayments.Contract.GetBtcEscrowTerms(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetBtcInstructionNonce is a free data retrieval call binding the contract method 0x196153d7.
//
// Solidity: function getBtcInstructionNonce((bytes32,string) _account, uint64 _sequencePosition) view returns(uint64 _nonce)
func (_WalletPayments *WalletPaymentsCaller) GetBtcInstructionNonce(opts *bind.CallOpts, _account WalletAccount, _sequencePosition uint64) (uint64, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getBtcInstructionNonce", _account, _sequencePosition)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetBtcInstructionNonce is a free data retrieval call binding the contract method 0x196153d7.
//
// Solidity: function getBtcInstructionNonce((bytes32,string) _account, uint64 _sequencePosition) view returns(uint64 _nonce)
func (_WalletPayments *WalletPaymentsSession) GetBtcInstructionNonce(_account WalletAccount, _sequencePosition uint64) (uint64, error) {
	return _WalletPayments.Contract.GetBtcInstructionNonce(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetBtcInstructionNonce is a free data retrieval call binding the contract method 0x196153d7.
//
// Solidity: function getBtcInstructionNonce((bytes32,string) _account, uint64 _sequencePosition) view returns(uint64 _nonce)
func (_WalletPayments *WalletPaymentsCallerSession) GetBtcInstructionNonce(_account WalletAccount, _sequencePosition uint64) (uint64, error) {
	return _WalletPayments.Contract.GetBtcInstructionNonce(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetBtcLaneStates is a free data retrieval call binding the contract method 0xc717ca02.
//
// Solidity: function getBtcLaneStates((bytes32,string) _account) view returns(((bytes32,uint32,uint64),(bool,uint64),uint64,(uint8,uint32,uint64,uint64,uint64,bool,bool,bool),uint64,(bytes32,bytes32,address,uint64,uint128)[],(bytes32,bytes32,uint32)[])[] _lanes, uint64 _nextUnconfirmedPosition, uint64 _nextSequencePosition)
func (_WalletPayments *WalletPaymentsCaller) GetBtcLaneStates(opts *bind.CallOpts, _account WalletAccount) (struct {
	Lanes                   []IBtcAccountStatesBtcLaneState
	NextUnconfirmedPosition uint64
	NextSequencePosition    uint64
}, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getBtcLaneStates", _account)

	outstruct := new(struct {
		Lanes                   []IBtcAccountStatesBtcLaneState
		NextUnconfirmedPosition uint64
		NextSequencePosition    uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Lanes = *abi.ConvertType(out[0], new([]IBtcAccountStatesBtcLaneState)).(*[]IBtcAccountStatesBtcLaneState)
	outstruct.NextUnconfirmedPosition = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.NextSequencePosition = *abi.ConvertType(out[2], new(uint64)).(*uint64)

	return *outstruct, err

}

// GetBtcLaneStates is a free data retrieval call binding the contract method 0xc717ca02.
//
// Solidity: function getBtcLaneStates((bytes32,string) _account) view returns(((bytes32,uint32,uint64),(bool,uint64),uint64,(uint8,uint32,uint64,uint64,uint64,bool,bool,bool),uint64,(bytes32,bytes32,address,uint64,uint128)[],(bytes32,bytes32,uint32)[])[] _lanes, uint64 _nextUnconfirmedPosition, uint64 _nextSequencePosition)
func (_WalletPayments *WalletPaymentsSession) GetBtcLaneStates(_account WalletAccount) (struct {
	Lanes                   []IBtcAccountStatesBtcLaneState
	NextUnconfirmedPosition uint64
	NextSequencePosition    uint64
}, error) {
	return _WalletPayments.Contract.GetBtcLaneStates(&_WalletPayments.CallOpts, _account)
}

// GetBtcLaneStates is a free data retrieval call binding the contract method 0xc717ca02.
//
// Solidity: function getBtcLaneStates((bytes32,string) _account) view returns(((bytes32,uint32,uint64),(bool,uint64),uint64,(uint8,uint32,uint64,uint64,uint64,bool,bool,bool),uint64,(bytes32,bytes32,address,uint64,uint128)[],(bytes32,bytes32,uint32)[])[] _lanes, uint64 _nextUnconfirmedPosition, uint64 _nextSequencePosition)
func (_WalletPayments *WalletPaymentsCallerSession) GetBtcLaneStates(_account WalletAccount) (struct {
	Lanes                   []IBtcAccountStatesBtcLaneState
	NextUnconfirmedPosition uint64
	NextSequencePosition    uint64
}, error) {
	return _WalletPayments.Contract.GetBtcLaneStates(&_WalletPayments.CallOpts, _account)
}

// GetBtcLeader is a free data retrieval call binding the contract method 0xbd1e31bd.
//
// Solidity: function getBtcLeader((bytes32,string) _account, uint64 _generation) view returns((uint64,uint32,uint32,uint64,uint32,uint32,bytes32,bytes32,address,uint64,uint128,uint128) _leader, (uint32,uint64,uint32,bytes32,bytes32) _commitment)
func (_WalletPayments *WalletPaymentsCaller) GetBtcLeader(opts *bind.CallOpts, _account WalletAccount, _generation uint64) (struct {
	Leader     ICspProposalsLeader
	Commitment IBtcAccountsBtcProposalCommitment
}, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getBtcLeader", _account, _generation)

	outstruct := new(struct {
		Leader     ICspProposalsLeader
		Commitment IBtcAccountsBtcProposalCommitment
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Leader = *abi.ConvertType(out[0], new(ICspProposalsLeader)).(*ICspProposalsLeader)
	outstruct.Commitment = *abi.ConvertType(out[1], new(IBtcAccountsBtcProposalCommitment)).(*IBtcAccountsBtcProposalCommitment)

	return *outstruct, err

}

// GetBtcLeader is a free data retrieval call binding the contract method 0xbd1e31bd.
//
// Solidity: function getBtcLeader((bytes32,string) _account, uint64 _generation) view returns((uint64,uint32,uint32,uint64,uint32,uint32,bytes32,bytes32,address,uint64,uint128,uint128) _leader, (uint32,uint64,uint32,bytes32,bytes32) _commitment)
func (_WalletPayments *WalletPaymentsSession) GetBtcLeader(_account WalletAccount, _generation uint64) (struct {
	Leader     ICspProposalsLeader
	Commitment IBtcAccountsBtcProposalCommitment
}, error) {
	return _WalletPayments.Contract.GetBtcLeader(&_WalletPayments.CallOpts, _account, _generation)
}

// GetBtcLeader is a free data retrieval call binding the contract method 0xbd1e31bd.
//
// Solidity: function getBtcLeader((bytes32,string) _account, uint64 _generation) view returns((uint64,uint32,uint32,uint64,uint32,uint32,bytes32,bytes32,address,uint64,uint128,uint128) _leader, (uint32,uint64,uint32,bytes32,bytes32) _commitment)
func (_WalletPayments *WalletPaymentsCallerSession) GetBtcLeader(_account WalletAccount, _generation uint64) (struct {
	Leader     ICspProposalsLeader
	Commitment IBtcAccountsBtcProposalCommitment
}, error) {
	return _WalletPayments.Contract.GetBtcLeader(&_WalletPayments.CallOpts, _account, _generation)
}

// GetBtcParams is a free data retrieval call binding the contract method 0x5d2cf8c9.
//
// Solidity: function getBtcParams((bytes32,string) _account) view returns((uint8,uint32,uint16,uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint32,uint16,uint8,uint16,uint16,uint32) _params)
func (_WalletPayments *WalletPaymentsCaller) GetBtcParams(opts *bind.CallOpts, _account WalletAccount) (IBtcParamsBtcConsensusParams, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getBtcParams", _account)

	if err != nil {
		return *new(IBtcParamsBtcConsensusParams), err
	}

	out0 := *abi.ConvertType(out[0], new(IBtcParamsBtcConsensusParams)).(*IBtcParamsBtcConsensusParams)

	return out0, err

}

// GetBtcParams is a free data retrieval call binding the contract method 0x5d2cf8c9.
//
// Solidity: function getBtcParams((bytes32,string) _account) view returns((uint8,uint32,uint16,uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint32,uint16,uint8,uint16,uint16,uint32) _params)
func (_WalletPayments *WalletPaymentsSession) GetBtcParams(_account WalletAccount) (IBtcParamsBtcConsensusParams, error) {
	return _WalletPayments.Contract.GetBtcParams(&_WalletPayments.CallOpts, _account)
}

// GetBtcParams is a free data retrieval call binding the contract method 0x5d2cf8c9.
//
// Solidity: function getBtcParams((bytes32,string) _account) view returns((uint8,uint32,uint16,uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint32,uint16,uint8,uint16,uint16,uint32) _params)
func (_WalletPayments *WalletPaymentsCallerSession) GetBtcParams(_account WalletAccount) (IBtcParamsBtcConsensusParams, error) {
	return _WalletPayments.Contract.GetBtcParams(&_WalletPayments.CallOpts, _account)
}

// GetBtcProposalCommitment is a free data retrieval call binding the contract method 0xa27afb27.
//
// Solidity: function getBtcProposalCommitment((bytes32,string) _account, uint64 _generation) view returns((uint32,uint64,uint32,bytes32,bytes32) _commitment)
func (_WalletPayments *WalletPaymentsCaller) GetBtcProposalCommitment(opts *bind.CallOpts, _account WalletAccount, _generation uint64) (IBtcAccountsBtcProposalCommitment, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getBtcProposalCommitment", _account, _generation)

	if err != nil {
		return *new(IBtcAccountsBtcProposalCommitment), err
	}

	out0 := *abi.ConvertType(out[0], new(IBtcAccountsBtcProposalCommitment)).(*IBtcAccountsBtcProposalCommitment)

	return out0, err

}

// GetBtcProposalCommitment is a free data retrieval call binding the contract method 0xa27afb27.
//
// Solidity: function getBtcProposalCommitment((bytes32,string) _account, uint64 _generation) view returns((uint32,uint64,uint32,bytes32,bytes32) _commitment)
func (_WalletPayments *WalletPaymentsSession) GetBtcProposalCommitment(_account WalletAccount, _generation uint64) (IBtcAccountsBtcProposalCommitment, error) {
	return _WalletPayments.Contract.GetBtcProposalCommitment(&_WalletPayments.CallOpts, _account, _generation)
}

// GetBtcProposalCommitment is a free data retrieval call binding the contract method 0xa27afb27.
//
// Solidity: function getBtcProposalCommitment((bytes32,string) _account, uint64 _generation) view returns((uint32,uint64,uint32,bytes32,bytes32) _commitment)
func (_WalletPayments *WalletPaymentsCallerSession) GetBtcProposalCommitment(_account WalletAccount, _generation uint64) (IBtcAccountsBtcProposalCommitment, error) {
	return _WalletPayments.Contract.GetBtcProposalCommitment(&_WalletPayments.CallOpts, _account, _generation)
}

// GetChainKind is a free data retrieval call binding the contract method 0x8bfd1e8a.
//
// Solidity: function getChainKind(bytes32 _sourceId) view returns(uint8 _chainKind)
func (_WalletPayments *WalletPaymentsCaller) GetChainKind(opts *bind.CallOpts, _sourceId [32]byte) (uint8, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getChainKind", _sourceId)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// GetChainKind is a free data retrieval call binding the contract method 0x8bfd1e8a.
//
// Solidity: function getChainKind(bytes32 _sourceId) view returns(uint8 _chainKind)
func (_WalletPayments *WalletPaymentsSession) GetChainKind(_sourceId [32]byte) (uint8, error) {
	return _WalletPayments.Contract.GetChainKind(&_WalletPayments.CallOpts, _sourceId)
}

// GetChainKind is a free data retrieval call binding the contract method 0x8bfd1e8a.
//
// Solidity: function getChainKind(bytes32 _sourceId) view returns(uint8 _chainKind)
func (_WalletPayments *WalletPaymentsCallerSession) GetChainKind(_sourceId [32]byte) (uint8, error) {
	return _WalletPayments.Contract.GetChainKind(&_WalletPayments.CallOpts, _sourceId)
}

// GetChangeAddress is a free data retrieval call binding the contract method 0x6947f534.
//
// Solidity: function getChangeAddress((bytes32,string) _account) view returns(string _changeAddress)
func (_WalletPayments *WalletPaymentsCaller) GetChangeAddress(opts *bind.CallOpts, _account WalletAccount) (string, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getChangeAddress", _account)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// GetChangeAddress is a free data retrieval call binding the contract method 0x6947f534.
//
// Solidity: function getChangeAddress((bytes32,string) _account) view returns(string _changeAddress)
func (_WalletPayments *WalletPaymentsSession) GetChangeAddress(_account WalletAccount) (string, error) {
	return _WalletPayments.Contract.GetChangeAddress(&_WalletPayments.CallOpts, _account)
}

// GetChangeAddress is a free data retrieval call binding the contract method 0x6947f534.
//
// Solidity: function getChangeAddress((bytes32,string) _account) view returns(string _changeAddress)
func (_WalletPayments *WalletPaymentsCallerSession) GetChangeAddress(_account WalletAccount) (string, error) {
	return _WalletPayments.Contract.GetChangeAddress(&_WalletPayments.CallOpts, _account)
}

// GetCspAccount is a free data retrieval call binding the contract method 0xc154c258.
//
// Solidity: function getCspAccount(address _walletRegistry, bytes32 _walletId, uint32 _accountIndex) view returns((bytes32,string) _account)
func (_WalletPayments *WalletPaymentsCaller) GetCspAccount(opts *bind.CallOpts, _walletRegistry common.Address, _walletId [32]byte, _accountIndex uint32) (WalletAccount, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getCspAccount", _walletRegistry, _walletId, _accountIndex)

	if err != nil {
		return *new(WalletAccount), err
	}

	out0 := *abi.ConvertType(out[0], new(WalletAccount)).(*WalletAccount)

	return out0, err

}

// GetCspAccount is a free data retrieval call binding the contract method 0xc154c258.
//
// Solidity: function getCspAccount(address _walletRegistry, bytes32 _walletId, uint32 _accountIndex) view returns((bytes32,string) _account)
func (_WalletPayments *WalletPaymentsSession) GetCspAccount(_walletRegistry common.Address, _walletId [32]byte, _accountIndex uint32) (WalletAccount, error) {
	return _WalletPayments.Contract.GetCspAccount(&_WalletPayments.CallOpts, _walletRegistry, _walletId, _accountIndex)
}

// GetCspAccount is a free data retrieval call binding the contract method 0xc154c258.
//
// Solidity: function getCspAccount(address _walletRegistry, bytes32 _walletId, uint32 _accountIndex) view returns((bytes32,string) _account)
func (_WalletPayments *WalletPaymentsCallerSession) GetCspAccount(_walletRegistry common.Address, _walletId [32]byte, _accountIndex uint32) (WalletAccount, error) {
	return _WalletPayments.Contract.GetCspAccount(&_WalletPayments.CallOpts, _walletRegistry, _walletId, _accountIndex)
}

// GetCspAccountWallet is a free data retrieval call binding the contract method 0x409bf1c5.
//
// Solidity: function getCspAccountWallet((bytes32,string) _account) view returns(address _walletRegistry, bytes32 _walletId, uint32 _accountIndex)
func (_WalletPayments *WalletPaymentsCaller) GetCspAccountWallet(opts *bind.CallOpts, _account WalletAccount) (struct {
	WalletRegistry common.Address
	WalletId       [32]byte
	AccountIndex   uint32
}, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getCspAccountWallet", _account)

	outstruct := new(struct {
		WalletRegistry common.Address
		WalletId       [32]byte
		AccountIndex   uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.WalletRegistry = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.WalletId = *abi.ConvertType(out[1], new([32]byte)).(*[32]byte)
	outstruct.AccountIndex = *abi.ConvertType(out[2], new(uint32)).(*uint32)

	return *outstruct, err

}

// GetCspAccountWallet is a free data retrieval call binding the contract method 0x409bf1c5.
//
// Solidity: function getCspAccountWallet((bytes32,string) _account) view returns(address _walletRegistry, bytes32 _walletId, uint32 _accountIndex)
func (_WalletPayments *WalletPaymentsSession) GetCspAccountWallet(_account WalletAccount) (struct {
	WalletRegistry common.Address
	WalletId       [32]byte
	AccountIndex   uint32
}, error) {
	return _WalletPayments.Contract.GetCspAccountWallet(&_WalletPayments.CallOpts, _account)
}

// GetCspAccountWallet is a free data retrieval call binding the contract method 0x409bf1c5.
//
// Solidity: function getCspAccountWallet((bytes32,string) _account) view returns(address _walletRegistry, bytes32 _walletId, uint32 _accountIndex)
func (_WalletPayments *WalletPaymentsCallerSession) GetCspAccountWallet(_account WalletAccount) (struct {
	WalletRegistry common.Address
	WalletId       [32]byte
	AccountIndex   uint32
}, error) {
	return _WalletPayments.Contract.GetCspAccountWallet(&_WalletPayments.CallOpts, _account)
}

// GetCspSourceSettings is a free data retrieval call binding the contract method 0xed856dd2.
//
// Solidity: function getCspSourceSettings(bytes32 _sourceId) view returns((uint16,uint8,uint128) _settings)
func (_WalletPayments *WalletPaymentsCaller) GetCspSourceSettings(opts *bind.CallOpts, _sourceId [32]byte) (ICspProposalsCspSourceSettings, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getCspSourceSettings", _sourceId)

	if err != nil {
		return *new(ICspProposalsCspSourceSettings), err
	}

	out0 := *abi.ConvertType(out[0], new(ICspProposalsCspSourceSettings)).(*ICspProposalsCspSourceSettings)

	return out0, err

}

// GetCspSourceSettings is a free data retrieval call binding the contract method 0xed856dd2.
//
// Solidity: function getCspSourceSettings(bytes32 _sourceId) view returns((uint16,uint8,uint128) _settings)
func (_WalletPayments *WalletPaymentsSession) GetCspSourceSettings(_sourceId [32]byte) (ICspProposalsCspSourceSettings, error) {
	return _WalletPayments.Contract.GetCspSourceSettings(&_WalletPayments.CallOpts, _sourceId)
}

// GetCspSourceSettings is a free data retrieval call binding the contract method 0xed856dd2.
//
// Solidity: function getCspSourceSettings(bytes32 _sourceId) view returns((uint16,uint8,uint128) _settings)
func (_WalletPayments *WalletPaymentsCallerSession) GetCspSourceSettings(_sourceId [32]byte) (ICspProposalsCspSourceSettings, error) {
	return _WalletPayments.Contract.GetCspSourceSettings(&_WalletPayments.CallOpts, _sourceId)
}

// GetDefaultProposers is a free data retrieval call binding the contract method 0xaae568bf.
//
// Solidity: function getDefaultProposers(bytes32 _sourceId) view returns(address[] _proposers)
func (_WalletPayments *WalletPaymentsCaller) GetDefaultProposers(opts *bind.CallOpts, _sourceId [32]byte) ([]common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getDefaultProposers", _sourceId)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetDefaultProposers is a free data retrieval call binding the contract method 0xaae568bf.
//
// Solidity: function getDefaultProposers(bytes32 _sourceId) view returns(address[] _proposers)
func (_WalletPayments *WalletPaymentsSession) GetDefaultProposers(_sourceId [32]byte) ([]common.Address, error) {
	return _WalletPayments.Contract.GetDefaultProposers(&_WalletPayments.CallOpts, _sourceId)
}

// GetDefaultProposers is a free data retrieval call binding the contract method 0xaae568bf.
//
// Solidity: function getDefaultProposers(bytes32 _sourceId) view returns(address[] _proposers)
func (_WalletPayments *WalletPaymentsCallerSession) GetDefaultProposers(_sourceId [32]byte) ([]common.Address, error) {
	return _WalletPayments.Contract.GetDefaultProposers(&_WalletPayments.CallOpts, _sourceId)
}

// GetEffectiveFeeSchedule is a free data retrieval call binding the contract method 0xf8f7f7fe.
//
// Solidity: function getEffectiveFeeSchedule((bytes32,string) _account) view returns(bytes _feeSchedule)
func (_WalletPayments *WalletPaymentsCaller) GetEffectiveFeeSchedule(opts *bind.CallOpts, _account WalletAccount) ([]byte, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getEffectiveFeeSchedule", _account)

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// GetEffectiveFeeSchedule is a free data retrieval call binding the contract method 0xf8f7f7fe.
//
// Solidity: function getEffectiveFeeSchedule((bytes32,string) _account) view returns(bytes _feeSchedule)
func (_WalletPayments *WalletPaymentsSession) GetEffectiveFeeSchedule(_account WalletAccount) ([]byte, error) {
	return _WalletPayments.Contract.GetEffectiveFeeSchedule(&_WalletPayments.CallOpts, _account)
}

// GetEffectiveFeeSchedule is a free data retrieval call binding the contract method 0xf8f7f7fe.
//
// Solidity: function getEffectiveFeeSchedule((bytes32,string) _account) view returns(bytes _feeSchedule)
func (_WalletPayments *WalletPaymentsCallerSession) GetEffectiveFeeSchedule(_account WalletAccount) ([]byte, error) {
	return _WalletPayments.Contract.GetEffectiveFeeSchedule(&_WalletPayments.CallOpts, _account)
}

// GetEffectiveProposers is a free data retrieval call binding the contract method 0x6ee2678f.
//
// Solidity: function getEffectiveProposers((bytes32,string) _account) view returns(address[] _proposers)
func (_WalletPayments *WalletPaymentsCaller) GetEffectiveProposers(opts *bind.CallOpts, _account WalletAccount) ([]common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getEffectiveProposers", _account)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetEffectiveProposers is a free data retrieval call binding the contract method 0x6ee2678f.
//
// Solidity: function getEffectiveProposers((bytes32,string) _account) view returns(address[] _proposers)
func (_WalletPayments *WalletPaymentsSession) GetEffectiveProposers(_account WalletAccount) ([]common.Address, error) {
	return _WalletPayments.Contract.GetEffectiveProposers(&_WalletPayments.CallOpts, _account)
}

// GetEffectiveProposers is a free data retrieval call binding the contract method 0x6ee2678f.
//
// Solidity: function getEffectiveProposers((bytes32,string) _account) view returns(address[] _proposers)
func (_WalletPayments *WalletPaymentsCallerSession) GetEffectiveProposers(_account WalletAccount) ([]common.Address, error) {
	return _WalletPayments.Contract.GetEffectiveProposers(&_WalletPayments.CallOpts, _account)
}

// GetEligible is a free data retrieval call binding the contract method 0xc475a77a.
//
// Solidity: function getEligible((bytes32,string) _account) view returns((uint64,uint32,uint64) _eligible)
func (_WalletPayments *WalletPaymentsCaller) GetEligible(opts *bind.CallOpts, _account WalletAccount) (ICspInstructionsEligible, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getEligible", _account)

	if err != nil {
		return *new(ICspInstructionsEligible), err
	}

	out0 := *abi.ConvertType(out[0], new(ICspInstructionsEligible)).(*ICspInstructionsEligible)

	return out0, err

}

// GetEligible is a free data retrieval call binding the contract method 0xc475a77a.
//
// Solidity: function getEligible((bytes32,string) _account) view returns((uint64,uint32,uint64) _eligible)
func (_WalletPayments *WalletPaymentsSession) GetEligible(_account WalletAccount) (ICspInstructionsEligible, error) {
	return _WalletPayments.Contract.GetEligible(&_WalletPayments.CallOpts, _account)
}

// GetEligible is a free data retrieval call binding the contract method 0xc475a77a.
//
// Solidity: function getEligible((bytes32,string) _account) view returns((uint64,uint32,uint64) _eligible)
func (_WalletPayments *WalletPaymentsCallerSession) GetEligible(_account WalletAccount) (ICspInstructionsEligible, error) {
	return _WalletPayments.Contract.GetEligible(&_WalletPayments.CallOpts, _account)
}

// GetEscrow is a free data retrieval call binding the contract method 0x8bce253d.
//
// Solidity: function getEscrow((bytes32,string) _account, uint64 _operationId) view returns((bytes32,uint256,uint64,bytes) _terms)
func (_WalletPayments *WalletPaymentsCaller) GetEscrow(opts *bind.CallOpts, _account WalletAccount, _operationId uint64) (IEscrowsEscrowTerms, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getEscrow", _account, _operationId)

	if err != nil {
		return *new(IEscrowsEscrowTerms), err
	}

	out0 := *abi.ConvertType(out[0], new(IEscrowsEscrowTerms)).(*IEscrowsEscrowTerms)

	return out0, err

}

// GetEscrow is a free data retrieval call binding the contract method 0x8bce253d.
//
// Solidity: function getEscrow((bytes32,string) _account, uint64 _operationId) view returns((bytes32,uint256,uint64,bytes) _terms)
func (_WalletPayments *WalletPaymentsSession) GetEscrow(_account WalletAccount, _operationId uint64) (IEscrowsEscrowTerms, error) {
	return _WalletPayments.Contract.GetEscrow(&_WalletPayments.CallOpts, _account, _operationId)
}

// GetEscrow is a free data retrieval call binding the contract method 0x8bce253d.
//
// Solidity: function getEscrow((bytes32,string) _account, uint64 _operationId) view returns((bytes32,uint256,uint64,bytes) _terms)
func (_WalletPayments *WalletPaymentsCallerSession) GetEscrow(_account WalletAccount, _operationId uint64) (IEscrowsEscrowTerms, error) {
	return _WalletPayments.Contract.GetEscrow(&_WalletPayments.CallOpts, _account, _operationId)
}

// GetEscrowProfile is a free data retrieval call binding the contract method 0xc81daa06.
//
// Solidity: function getEscrowProfile((bytes32,string) _account) view returns(bytes _counterparty)
func (_WalletPayments *WalletPaymentsCaller) GetEscrowProfile(opts *bind.CallOpts, _account WalletAccount) ([]byte, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getEscrowProfile", _account)

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// GetEscrowProfile is a free data retrieval call binding the contract method 0xc81daa06.
//
// Solidity: function getEscrowProfile((bytes32,string) _account) view returns(bytes _counterparty)
func (_WalletPayments *WalletPaymentsSession) GetEscrowProfile(_account WalletAccount) ([]byte, error) {
	return _WalletPayments.Contract.GetEscrowProfile(&_WalletPayments.CallOpts, _account)
}

// GetEscrowProfile is a free data retrieval call binding the contract method 0xc81daa06.
//
// Solidity: function getEscrowProfile((bytes32,string) _account) view returns(bytes _counterparty)
func (_WalletPayments *WalletPaymentsCallerSession) GetEscrowProfile(_account WalletAccount) ([]byte, error) {
	return _WalletPayments.Contract.GetEscrowProfile(&_WalletPayments.CallOpts, _account)
}

// GetFdc2ProofPolicy is a free data retrieval call binding the contract method 0xa3457d77.
//
// Solidity: function getFdc2ProofPolicy() view returns((uint16,uint16) _policy)
func (_WalletPayments *WalletPaymentsCaller) GetFdc2ProofPolicy(opts *bind.CallOpts) (IFdc2ProofPolicyProofPolicy, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getFdc2ProofPolicy")

	if err != nil {
		return *new(IFdc2ProofPolicyProofPolicy), err
	}

	out0 := *abi.ConvertType(out[0], new(IFdc2ProofPolicyProofPolicy)).(*IFdc2ProofPolicyProofPolicy)

	return out0, err

}

// GetFdc2ProofPolicy is a free data retrieval call binding the contract method 0xa3457d77.
//
// Solidity: function getFdc2ProofPolicy() view returns((uint16,uint16) _policy)
func (_WalletPayments *WalletPaymentsSession) GetFdc2ProofPolicy() (IFdc2ProofPolicyProofPolicy, error) {
	return _WalletPayments.Contract.GetFdc2ProofPolicy(&_WalletPayments.CallOpts)
}

// GetFdc2ProofPolicy is a free data retrieval call binding the contract method 0xa3457d77.
//
// Solidity: function getFdc2ProofPolicy() view returns((uint16,uint16) _policy)
func (_WalletPayments *WalletPaymentsCallerSession) GetFdc2ProofPolicy() (IFdc2ProofPolicyProofPolicy, error) {
	return _WalletPayments.Contract.GetFdc2ProofPolicy(&_WalletPayments.CallOpts)
}

// GetFeePool is a free data retrieval call binding the contract method 0x5d889e1f.
//
// Solidity: function getFeePool((bytes32,string) _account) view returns(uint256 _balance, uint256 _reserved)
func (_WalletPayments *WalletPaymentsCaller) GetFeePool(opts *bind.CallOpts, _account WalletAccount) (struct {
	Balance  *big.Int
	Reserved *big.Int
}, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getFeePool", _account)

	outstruct := new(struct {
		Balance  *big.Int
		Reserved *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Balance = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Reserved = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetFeePool is a free data retrieval call binding the contract method 0x5d889e1f.
//
// Solidity: function getFeePool((bytes32,string) _account) view returns(uint256 _balance, uint256 _reserved)
func (_WalletPayments *WalletPaymentsSession) GetFeePool(_account WalletAccount) (struct {
	Balance  *big.Int
	Reserved *big.Int
}, error) {
	return _WalletPayments.Contract.GetFeePool(&_WalletPayments.CallOpts, _account)
}

// GetFeePool is a free data retrieval call binding the contract method 0x5d889e1f.
//
// Solidity: function getFeePool((bytes32,string) _account) view returns(uint256 _balance, uint256 _reserved)
func (_WalletPayments *WalletPaymentsCallerSession) GetFeePool(_account WalletAccount) (struct {
	Balance  *big.Int
	Reserved *big.Int
}, error) {
	return _WalletPayments.Contract.GetFeePool(&_WalletPayments.CallOpts, _account)
}

// GetFeeScheduleLimits is a free data retrieval call binding the contract method 0x841c71dd.
//
// Solidity: function getFeeScheduleLimits(bytes32 _sourceId) view returns((uint8,uint16) _config)
func (_WalletPayments *WalletPaymentsCaller) GetFeeScheduleLimits(opts *bind.CallOpts, _sourceId [32]byte) (IFeeSchedulesFeeScheduleLimits, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getFeeScheduleLimits", _sourceId)

	if err != nil {
		return *new(IFeeSchedulesFeeScheduleLimits), err
	}

	out0 := *abi.ConvertType(out[0], new(IFeeSchedulesFeeScheduleLimits)).(*IFeeSchedulesFeeScheduleLimits)

	return out0, err

}

// GetFeeScheduleLimits is a free data retrieval call binding the contract method 0x841c71dd.
//
// Solidity: function getFeeScheduleLimits(bytes32 _sourceId) view returns((uint8,uint16) _config)
func (_WalletPayments *WalletPaymentsSession) GetFeeScheduleLimits(_sourceId [32]byte) (IFeeSchedulesFeeScheduleLimits, error) {
	return _WalletPayments.Contract.GetFeeScheduleLimits(&_WalletPayments.CallOpts, _sourceId)
}

// GetFeeScheduleLimits is a free data retrieval call binding the contract method 0x841c71dd.
//
// Solidity: function getFeeScheduleLimits(bytes32 _sourceId) view returns((uint8,uint16) _config)
func (_WalletPayments *WalletPaymentsCallerSession) GetFeeScheduleLimits(_sourceId [32]byte) (IFeeSchedulesFeeScheduleLimits, error) {
	return _WalletPayments.Contract.GetFeeScheduleLimits(&_WalletPayments.CallOpts, _sourceId)
}

// GetFinalizedHash is a free data retrieval call binding the contract method 0x113b0c23.
//
// Solidity: function getFinalizedHash((bytes32,string) _account, uint64 _generation) view returns(bytes32 _packageHash)
func (_WalletPayments *WalletPaymentsCaller) GetFinalizedHash(opts *bind.CallOpts, _account WalletAccount, _generation uint64) ([32]byte, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getFinalizedHash", _account, _generation)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetFinalizedHash is a free data retrieval call binding the contract method 0x113b0c23.
//
// Solidity: function getFinalizedHash((bytes32,string) _account, uint64 _generation) view returns(bytes32 _packageHash)
func (_WalletPayments *WalletPaymentsSession) GetFinalizedHash(_account WalletAccount, _generation uint64) ([32]byte, error) {
	return _WalletPayments.Contract.GetFinalizedHash(&_WalletPayments.CallOpts, _account, _generation)
}

// GetFinalizedHash is a free data retrieval call binding the contract method 0x113b0c23.
//
// Solidity: function getFinalizedHash((bytes32,string) _account, uint64 _generation) view returns(bytes32 _packageHash)
func (_WalletPayments *WalletPaymentsCallerSession) GetFinalizedHash(_account WalletAccount, _generation uint64) ([32]byte, error) {
	return _WalletPayments.Contract.GetFinalizedHash(&_WalletPayments.CallOpts, _account, _generation)
}

// GetInitialNonce is a free data retrieval call binding the contract method 0x2bbba299.
//
// Solidity: function getInitialNonce((bytes32,string) _account) view returns(uint64 _initialNonce)
func (_WalletPayments *WalletPaymentsCaller) GetInitialNonce(opts *bind.CallOpts, _account WalletAccount) (uint64, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getInitialNonce", _account)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetInitialNonce is a free data retrieval call binding the contract method 0x2bbba299.
//
// Solidity: function getInitialNonce((bytes32,string) _account) view returns(uint64 _initialNonce)
func (_WalletPayments *WalletPaymentsSession) GetInitialNonce(_account WalletAccount) (uint64, error) {
	return _WalletPayments.Contract.GetInitialNonce(&_WalletPayments.CallOpts, _account)
}

// GetInitialNonce is a free data retrieval call binding the contract method 0x2bbba299.
//
// Solidity: function getInitialNonce((bytes32,string) _account) view returns(uint64 _initialNonce)
func (_WalletPayments *WalletPaymentsCallerSession) GetInitialNonce(_account WalletAccount) (uint64, error) {
	return _WalletPayments.Contract.GetInitialNonce(&_WalletPayments.CallOpts, _account)
}

// GetInstruction is a free data retrieval call binding the contract method 0x87e7e4ea.
//
// Solidity: function getInstruction((bytes32,string) _account, uint64 _sequencePosition) view returns((uint8,uint32,uint64,uint64,uint64,bool,bool,bool) _instruction)
func (_WalletPayments *WalletPaymentsCaller) GetInstruction(opts *bind.CallOpts, _account WalletAccount, _sequencePosition uint64) (ICspInstructionsInstructionRecord, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getInstruction", _account, _sequencePosition)

	if err != nil {
		return *new(ICspInstructionsInstructionRecord), err
	}

	out0 := *abi.ConvertType(out[0], new(ICspInstructionsInstructionRecord)).(*ICspInstructionsInstructionRecord)

	return out0, err

}

// GetInstruction is a free data retrieval call binding the contract method 0x87e7e4ea.
//
// Solidity: function getInstruction((bytes32,string) _account, uint64 _sequencePosition) view returns((uint8,uint32,uint64,uint64,uint64,bool,bool,bool) _instruction)
func (_WalletPayments *WalletPaymentsSession) GetInstruction(_account WalletAccount, _sequencePosition uint64) (ICspInstructionsInstructionRecord, error) {
	return _WalletPayments.Contract.GetInstruction(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetInstruction is a free data retrieval call binding the contract method 0x87e7e4ea.
//
// Solidity: function getInstruction((bytes32,string) _account, uint64 _sequencePosition) view returns((uint8,uint32,uint64,uint64,uint64,bool,bool,bool) _instruction)
func (_WalletPayments *WalletPaymentsCallerSession) GetInstruction(_account WalletAccount, _sequencePosition uint64) (ICspInstructionsInstructionRecord, error) {
	return _WalletPayments.Contract.GetInstruction(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetKeyType is a free data retrieval call binding the contract method 0x779d385a.
//
// Solidity: function getKeyType(bytes32 _sourceId) view returns(bytes32 _keyType)
func (_WalletPayments *WalletPaymentsCaller) GetKeyType(opts *bind.CallOpts, _sourceId [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getKeyType", _sourceId)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetKeyType is a free data retrieval call binding the contract method 0x779d385a.
//
// Solidity: function getKeyType(bytes32 _sourceId) view returns(bytes32 _keyType)
func (_WalletPayments *WalletPaymentsSession) GetKeyType(_sourceId [32]byte) ([32]byte, error) {
	return _WalletPayments.Contract.GetKeyType(&_WalletPayments.CallOpts, _sourceId)
}

// GetKeyType is a free data retrieval call binding the contract method 0x779d385a.
//
// Solidity: function getKeyType(bytes32 _sourceId) view returns(bytes32 _keyType)
func (_WalletPayments *WalletPaymentsCallerSession) GetKeyType(_sourceId [32]byte) ([32]byte, error) {
	return _WalletPayments.Contract.GetKeyType(&_WalletPayments.CallOpts, _sourceId)
}

// GetLaneLastSettled is a free data retrieval call binding the contract method 0x5c9c71f1.
//
// Solidity: function getLaneLastSettled((bytes32,string) _account, uint32 _lane) view returns((bool,uint64) _use)
func (_WalletPayments *WalletPaymentsCaller) GetLaneLastSettled(opts *bind.CallOpts, _account WalletAccount, _lane uint32) (ICspInstructionsLaneUse, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getLaneLastSettled", _account, _lane)

	if err != nil {
		return *new(ICspInstructionsLaneUse), err
	}

	out0 := *abi.ConvertType(out[0], new(ICspInstructionsLaneUse)).(*ICspInstructionsLaneUse)

	return out0, err

}

// GetLaneLastSettled is a free data retrieval call binding the contract method 0x5c9c71f1.
//
// Solidity: function getLaneLastSettled((bytes32,string) _account, uint32 _lane) view returns((bool,uint64) _use)
func (_WalletPayments *WalletPaymentsSession) GetLaneLastSettled(_account WalletAccount, _lane uint32) (ICspInstructionsLaneUse, error) {
	return _WalletPayments.Contract.GetLaneLastSettled(&_WalletPayments.CallOpts, _account, _lane)
}

// GetLaneLastSettled is a free data retrieval call binding the contract method 0x5c9c71f1.
//
// Solidity: function getLaneLastSettled((bytes32,string) _account, uint32 _lane) view returns((bool,uint64) _use)
func (_WalletPayments *WalletPaymentsCallerSession) GetLaneLastSettled(_account WalletAccount, _lane uint32) (ICspInstructionsLaneUse, error) {
	return _WalletPayments.Contract.GetLaneLastSettled(&_WalletPayments.CallOpts, _account, _lane)
}

// GetLeader is a free data retrieval call binding the contract method 0x9db9ddf1.
//
// Solidity: function getLeader((bytes32,string) _account, uint64 _generation) view returns((uint64,uint32,uint32,uint64,uint32,uint32,bytes32,bytes32,address,uint64,uint128,uint128) _leader)
func (_WalletPayments *WalletPaymentsCaller) GetLeader(opts *bind.CallOpts, _account WalletAccount, _generation uint64) (ICspProposalsLeader, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getLeader", _account, _generation)

	if err != nil {
		return *new(ICspProposalsLeader), err
	}

	out0 := *abi.ConvertType(out[0], new(ICspProposalsLeader)).(*ICspProposalsLeader)

	return out0, err

}

// GetLeader is a free data retrieval call binding the contract method 0x9db9ddf1.
//
// Solidity: function getLeader((bytes32,string) _account, uint64 _generation) view returns((uint64,uint32,uint32,uint64,uint32,uint32,bytes32,bytes32,address,uint64,uint128,uint128) _leader)
func (_WalletPayments *WalletPaymentsSession) GetLeader(_account WalletAccount, _generation uint64) (ICspProposalsLeader, error) {
	return _WalletPayments.Contract.GetLeader(&_WalletPayments.CallOpts, _account, _generation)
}

// GetLeader is a free data retrieval call binding the contract method 0x9db9ddf1.
//
// Solidity: function getLeader((bytes32,string) _account, uint64 _generation) view returns((uint64,uint32,uint32,uint64,uint32,uint32,bytes32,bytes32,address,uint64,uint128,uint128) _leader)
func (_WalletPayments *WalletPaymentsCallerSession) GetLeader(_account WalletAccount, _generation uint64) (ICspProposalsLeader, error) {
	return _WalletPayments.Contract.GetLeader(&_WalletPayments.CallOpts, _account, _generation)
}

// GetNetwork is a free data retrieval call binding the contract method 0x07e4b7e9.
//
// Solidity: function getNetwork() view returns(uint8 _network)
func (_WalletPayments *WalletPaymentsCaller) GetNetwork(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getNetwork")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// GetNetwork is a free data retrieval call binding the contract method 0x07e4b7e9.
//
// Solidity: function getNetwork() view returns(uint8 _network)
func (_WalletPayments *WalletPaymentsSession) GetNetwork() (uint8, error) {
	return _WalletPayments.Contract.GetNetwork(&_WalletPayments.CallOpts)
}

// GetNetwork is a free data retrieval call binding the contract method 0x07e4b7e9.
//
// Solidity: function getNetwork() view returns(uint8 _network)
func (_WalletPayments *WalletPaymentsCallerSession) GetNetwork() (uint8, error) {
	return _WalletPayments.Contract.GetNetwork(&_WalletPayments.CallOpts)
}

// GetNextPaymentId is a free data retrieval call binding the contract method 0xfb49ac30.
//
// Solidity: function getNextPaymentId((bytes32,string) _account) view returns(uint64 _nextPaymentId)
func (_WalletPayments *WalletPaymentsCaller) GetNextPaymentId(opts *bind.CallOpts, _account WalletAccount) (uint64, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getNextPaymentId", _account)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetNextPaymentId is a free data retrieval call binding the contract method 0xfb49ac30.
//
// Solidity: function getNextPaymentId((bytes32,string) _account) view returns(uint64 _nextPaymentId)
func (_WalletPayments *WalletPaymentsSession) GetNextPaymentId(_account WalletAccount) (uint64, error) {
	return _WalletPayments.Contract.GetNextPaymentId(&_WalletPayments.CallOpts, _account)
}

// GetNextPaymentId is a free data retrieval call binding the contract method 0xfb49ac30.
//
// Solidity: function getNextPaymentId((bytes32,string) _account) view returns(uint64 _nextPaymentId)
func (_WalletPayments *WalletPaymentsCallerSession) GetNextPaymentId(_account WalletAccount) (uint64, error) {
	return _WalletPayments.Contract.GetNextPaymentId(&_WalletPayments.CallOpts, _account)
}

// GetNextPaymentIdAfter is a free data retrieval call binding the contract method 0x9270def2.
//
// Solidity: function getNextPaymentIdAfter((bytes32,string) _account, uint64 _sequencePosition) view returns(uint64 _nextPaymentId)
func (_WalletPayments *WalletPaymentsCaller) GetNextPaymentIdAfter(opts *bind.CallOpts, _account WalletAccount, _sequencePosition uint64) (uint64, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getNextPaymentIdAfter", _account, _sequencePosition)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetNextPaymentIdAfter is a free data retrieval call binding the contract method 0x9270def2.
//
// Solidity: function getNextPaymentIdAfter((bytes32,string) _account, uint64 _sequencePosition) view returns(uint64 _nextPaymentId)
func (_WalletPayments *WalletPaymentsSession) GetNextPaymentIdAfter(_account WalletAccount, _sequencePosition uint64) (uint64, error) {
	return _WalletPayments.Contract.GetNextPaymentIdAfter(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetNextPaymentIdAfter is a free data retrieval call binding the contract method 0x9270def2.
//
// Solidity: function getNextPaymentIdAfter((bytes32,string) _account, uint64 _sequencePosition) view returns(uint64 _nextPaymentId)
func (_WalletPayments *WalletPaymentsCallerSession) GetNextPaymentIdAfter(_account WalletAccount, _sequencePosition uint64) (uint64, error) {
	return _WalletPayments.Contract.GetNextPaymentIdAfter(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetNextSequencePosition is a free data retrieval call binding the contract method 0x7efb8ae6.
//
// Solidity: function getNextSequencePosition((bytes32,string) _account) view returns(uint64 _nextSequencePosition)
func (_WalletPayments *WalletPaymentsCaller) GetNextSequencePosition(opts *bind.CallOpts, _account WalletAccount) (uint64, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getNextSequencePosition", _account)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetNextSequencePosition is a free data retrieval call binding the contract method 0x7efb8ae6.
//
// Solidity: function getNextSequencePosition((bytes32,string) _account) view returns(uint64 _nextSequencePosition)
func (_WalletPayments *WalletPaymentsSession) GetNextSequencePosition(_account WalletAccount) (uint64, error) {
	return _WalletPayments.Contract.GetNextSequencePosition(&_WalletPayments.CallOpts, _account)
}

// GetNextSequencePosition is a free data retrieval call binding the contract method 0x7efb8ae6.
//
// Solidity: function getNextSequencePosition((bytes32,string) _account) view returns(uint64 _nextSequencePosition)
func (_WalletPayments *WalletPaymentsCallerSession) GetNextSequencePosition(_account WalletAccount) (uint64, error) {
	return _WalletPayments.Contract.GetNextSequencePosition(&_WalletPayments.CallOpts, _account)
}

// GetNextUnconfirmedPosition is a free data retrieval call binding the contract method 0x10e72662.
//
// Solidity: function getNextUnconfirmedPosition((bytes32,string) _account) view returns(uint64 _nextUnconfirmedPosition)
func (_WalletPayments *WalletPaymentsCaller) GetNextUnconfirmedPosition(opts *bind.CallOpts, _account WalletAccount) (uint64, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getNextUnconfirmedPosition", _account)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetNextUnconfirmedPosition is a free data retrieval call binding the contract method 0x10e72662.
//
// Solidity: function getNextUnconfirmedPosition((bytes32,string) _account) view returns(uint64 _nextUnconfirmedPosition)
func (_WalletPayments *WalletPaymentsSession) GetNextUnconfirmedPosition(_account WalletAccount) (uint64, error) {
	return _WalletPayments.Contract.GetNextUnconfirmedPosition(&_WalletPayments.CallOpts, _account)
}

// GetNextUnconfirmedPosition is a free data retrieval call binding the contract method 0x10e72662.
//
// Solidity: function getNextUnconfirmedPosition((bytes32,string) _account) view returns(uint64 _nextUnconfirmedPosition)
func (_WalletPayments *WalletPaymentsCallerSession) GetNextUnconfirmedPosition(_account WalletAccount) (uint64, error) {
	return _WalletPayments.Contract.GetNextUnconfirmedPosition(&_WalletPayments.CallOpts, _account)
}

// GetNextUnconsumedPaymentId is a free data retrieval call binding the contract method 0xf05af1b1.
//
// Solidity: function getNextUnconsumedPaymentId((bytes32,string) _account) view returns(uint64 _nextUnconsumedPaymentId)
func (_WalletPayments *WalletPaymentsCaller) GetNextUnconsumedPaymentId(opts *bind.CallOpts, _account WalletAccount) (uint64, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getNextUnconsumedPaymentId", _account)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetNextUnconsumedPaymentId is a free data retrieval call binding the contract method 0xf05af1b1.
//
// Solidity: function getNextUnconsumedPaymentId((bytes32,string) _account) view returns(uint64 _nextUnconsumedPaymentId)
func (_WalletPayments *WalletPaymentsSession) GetNextUnconsumedPaymentId(_account WalletAccount) (uint64, error) {
	return _WalletPayments.Contract.GetNextUnconsumedPaymentId(&_WalletPayments.CallOpts, _account)
}

// GetNextUnconsumedPaymentId is a free data retrieval call binding the contract method 0xf05af1b1.
//
// Solidity: function getNextUnconsumedPaymentId((bytes32,string) _account) view returns(uint64 _nextUnconsumedPaymentId)
func (_WalletPayments *WalletPaymentsCallerSession) GetNextUnconsumedPaymentId(_account WalletAccount) (uint64, error) {
	return _WalletPayments.Contract.GetNextUnconsumedPaymentId(&_WalletPayments.CallOpts, _account)
}

// GetNullifiedPaymentIds is a free data retrieval call binding the contract method 0x67135907.
//
// Solidity: function getNullifiedPaymentIds((bytes32,string) _account, uint64 _sequencePosition) view returns(uint64[] _nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsCaller) GetNullifiedPaymentIds(opts *bind.CallOpts, _account WalletAccount, _sequencePosition uint64) ([]uint64, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getNullifiedPaymentIds", _account, _sequencePosition)

	if err != nil {
		return *new([]uint64), err
	}

	out0 := *abi.ConvertType(out[0], new([]uint64)).(*[]uint64)

	return out0, err

}

// GetNullifiedPaymentIds is a free data retrieval call binding the contract method 0x67135907.
//
// Solidity: function getNullifiedPaymentIds((bytes32,string) _account, uint64 _sequencePosition) view returns(uint64[] _nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsSession) GetNullifiedPaymentIds(_account WalletAccount, _sequencePosition uint64) ([]uint64, error) {
	return _WalletPayments.Contract.GetNullifiedPaymentIds(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetNullifiedPaymentIds is a free data retrieval call binding the contract method 0x67135907.
//
// Solidity: function getNullifiedPaymentIds((bytes32,string) _account, uint64 _sequencePosition) view returns(uint64[] _nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsCallerSession) GetNullifiedPaymentIds(_account WalletAccount, _sequencePosition uint64) ([]uint64, error) {
	return _WalletPayments.Contract.GetNullifiedPaymentIds(&_WalletPayments.CallOpts, _account, _sequencePosition)
}

// GetNullifiedPaymentIdsInRange is a free data retrieval call binding the contract method 0xd1d8aa33.
//
// Solidity: function getNullifiedPaymentIdsInRange((bytes32,string) _account, uint64 _fromPaymentId, uint32 _count) view returns(uint64[] _nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsCaller) GetNullifiedPaymentIdsInRange(opts *bind.CallOpts, _account WalletAccount, _fromPaymentId uint64, _count uint32) ([]uint64, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getNullifiedPaymentIdsInRange", _account, _fromPaymentId, _count)

	if err != nil {
		return *new([]uint64), err
	}

	out0 := *abi.ConvertType(out[0], new([]uint64)).(*[]uint64)

	return out0, err

}

// GetNullifiedPaymentIdsInRange is a free data retrieval call binding the contract method 0xd1d8aa33.
//
// Solidity: function getNullifiedPaymentIdsInRange((bytes32,string) _account, uint64 _fromPaymentId, uint32 _count) view returns(uint64[] _nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsSession) GetNullifiedPaymentIdsInRange(_account WalletAccount, _fromPaymentId uint64, _count uint32) ([]uint64, error) {
	return _WalletPayments.Contract.GetNullifiedPaymentIdsInRange(&_WalletPayments.CallOpts, _account, _fromPaymentId, _count)
}

// GetNullifiedPaymentIdsInRange is a free data retrieval call binding the contract method 0xd1d8aa33.
//
// Solidity: function getNullifiedPaymentIdsInRange((bytes32,string) _account, uint64 _fromPaymentId, uint32 _count) view returns(uint64[] _nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsCallerSession) GetNullifiedPaymentIdsInRange(_account WalletAccount, _fromPaymentId uint64, _count uint32) ([]uint64, error) {
	return _WalletPayments.Contract.GetNullifiedPaymentIdsInRange(&_WalletPayments.CallOpts, _account, _fromPaymentId, _count)
}

// GetOpType is a free data retrieval call binding the contract method 0x1409b249.
//
// Solidity: function getOpType(bytes32 _sourceId) view returns(bytes32 _opType)
func (_WalletPayments *WalletPaymentsCaller) GetOpType(opts *bind.CallOpts, _sourceId [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getOpType", _sourceId)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetOpType is a free data retrieval call binding the contract method 0x1409b249.
//
// Solidity: function getOpType(bytes32 _sourceId) view returns(bytes32 _opType)
func (_WalletPayments *WalletPaymentsSession) GetOpType(_sourceId [32]byte) ([32]byte, error) {
	return _WalletPayments.Contract.GetOpType(&_WalletPayments.CallOpts, _sourceId)
}

// GetOpType is a free data retrieval call binding the contract method 0x1409b249.
//
// Solidity: function getOpType(bytes32 _sourceId) view returns(bytes32 _opType)
func (_WalletPayments *WalletPaymentsCallerSession) GetOpType(_sourceId [32]byte) ([32]byte, error) {
	return _WalletPayments.Contract.GetOpType(&_WalletPayments.CallOpts, _sourceId)
}

// GetOperationFee is a free data retrieval call binding the contract method 0x9f3379f4.
//
// Solidity: function getOperationFee((bytes32,string) _account, uint64 _operationId, bool _nullify) view returns(uint256 _fee)
func (_WalletPayments *WalletPaymentsCaller) GetOperationFee(opts *bind.CallOpts, _account WalletAccount, _operationId uint64, _nullify bool) (*big.Int, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getOperationFee", _account, _operationId, _nullify)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetOperationFee is a free data retrieval call binding the contract method 0x9f3379f4.
//
// Solidity: function getOperationFee((bytes32,string) _account, uint64 _operationId, bool _nullify) view returns(uint256 _fee)
func (_WalletPayments *WalletPaymentsSession) GetOperationFee(_account WalletAccount, _operationId uint64, _nullify bool) (*big.Int, error) {
	return _WalletPayments.Contract.GetOperationFee(&_WalletPayments.CallOpts, _account, _operationId, _nullify)
}

// GetOperationFee is a free data retrieval call binding the contract method 0x9f3379f4.
//
// Solidity: function getOperationFee((bytes32,string) _account, uint64 _operationId, bool _nullify) view returns(uint256 _fee)
func (_WalletPayments *WalletPaymentsCallerSession) GetOperationFee(_account WalletAccount, _operationId uint64, _nullify bool) (*big.Int, error) {
	return _WalletPayments.Contract.GetOperationFee(&_WalletPayments.CallOpts, _account, _operationId, _nullify)
}

// GetPaymentFee is a free data retrieval call binding the contract method 0x57abf78b.
//
// Solidity: function getPaymentFee((bytes32,string) _account, bytes32 _opCommand) view returns(uint256 _fee)
func (_WalletPayments *WalletPaymentsCaller) GetPaymentFee(opts *bind.CallOpts, _account WalletAccount, _opCommand [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getPaymentFee", _account, _opCommand)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPaymentFee is a free data retrieval call binding the contract method 0x57abf78b.
//
// Solidity: function getPaymentFee((bytes32,string) _account, bytes32 _opCommand) view returns(uint256 _fee)
func (_WalletPayments *WalletPaymentsSession) GetPaymentFee(_account WalletAccount, _opCommand [32]byte) (*big.Int, error) {
	return _WalletPayments.Contract.GetPaymentFee(&_WalletPayments.CallOpts, _account, _opCommand)
}

// GetPaymentFee is a free data retrieval call binding the contract method 0x57abf78b.
//
// Solidity: function getPaymentFee((bytes32,string) _account, bytes32 _opCommand) view returns(uint256 _fee)
func (_WalletPayments *WalletPaymentsCallerSession) GetPaymentFee(_account WalletAccount, _opCommand [32]byte) (*big.Int, error) {
	return _WalletPayments.Contract.GetPaymentFee(&_WalletPayments.CallOpts, _account, _opCommand)
}

// GetPaymentHash is a free data retrieval call binding the contract method 0x0079dfe8.
//
// Solidity: function getPaymentHash((bytes32,string) _account, uint64 _paymentId) view returns(bytes32 _paymentHash)
func (_WalletPayments *WalletPaymentsCaller) GetPaymentHash(opts *bind.CallOpts, _account WalletAccount, _paymentId uint64) ([32]byte, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getPaymentHash", _account, _paymentId)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetPaymentHash is a free data retrieval call binding the contract method 0x0079dfe8.
//
// Solidity: function getPaymentHash((bytes32,string) _account, uint64 _paymentId) view returns(bytes32 _paymentHash)
func (_WalletPayments *WalletPaymentsSession) GetPaymentHash(_account WalletAccount, _paymentId uint64) ([32]byte, error) {
	return _WalletPayments.Contract.GetPaymentHash(&_WalletPayments.CallOpts, _account, _paymentId)
}

// GetPaymentHash is a free data retrieval call binding the contract method 0x0079dfe8.
//
// Solidity: function getPaymentHash((bytes32,string) _account, uint64 _paymentId) view returns(bytes32 _paymentHash)
func (_WalletPayments *WalletPaymentsCallerSession) GetPaymentHash(_account WalletAccount, _paymentId uint64) ([32]byte, error) {
	return _WalletPayments.Contract.GetPaymentHash(&_WalletPayments.CallOpts, _account, _paymentId)
}

// GetPaymentModel is a free data retrieval call binding the contract method 0x2dcc442b.
//
// Solidity: function getPaymentModel(bytes32 _sourceId) view returns(uint8 _paymentModel)
func (_WalletPayments *WalletPaymentsCaller) GetPaymentModel(opts *bind.CallOpts, _sourceId [32]byte) (uint8, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getPaymentModel", _sourceId)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// GetPaymentModel is a free data retrieval call binding the contract method 0x2dcc442b.
//
// Solidity: function getPaymentModel(bytes32 _sourceId) view returns(uint8 _paymentModel)
func (_WalletPayments *WalletPaymentsSession) GetPaymentModel(_sourceId [32]byte) (uint8, error) {
	return _WalletPayments.Contract.GetPaymentModel(&_WalletPayments.CallOpts, _sourceId)
}

// GetPaymentModel is a free data retrieval call binding the contract method 0x2dcc442b.
//
// Solidity: function getPaymentModel(bytes32 _sourceId) view returns(uint8 _paymentModel)
func (_WalletPayments *WalletPaymentsCallerSession) GetPaymentModel(_sourceId [32]byte) (uint8, error) {
	return _WalletPayments.Contract.GetPaymentModel(&_WalletPayments.CallOpts, _sourceId)
}

// GetPendingPayments is a free data retrieval call binding the contract method 0x1a4611ef.
//
// Solidity: function getPendingPayments((bytes32,string) _account, uint32 _maxCount) view returns(uint64 _nextUnconsumedPaymentId, uint64 _nextPaymentId, (string,bytes,uint128,bytes32)[] _payments, uint64[] _nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsCaller) GetPendingPayments(opts *bind.CallOpts, _account WalletAccount, _maxCount uint32) (struct {
	NextUnconsumedPaymentId uint64
	NextPaymentId           uint64
	Payments                []ICspQueueQueuedPayment
	NullifiedPaymentIds     []uint64
}, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getPendingPayments", _account, _maxCount)

	outstruct := new(struct {
		NextUnconsumedPaymentId uint64
		NextPaymentId           uint64
		Payments                []ICspQueueQueuedPayment
		NullifiedPaymentIds     []uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.NextUnconsumedPaymentId = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.NextPaymentId = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.Payments = *abi.ConvertType(out[2], new([]ICspQueueQueuedPayment)).(*[]ICspQueueQueuedPayment)
	outstruct.NullifiedPaymentIds = *abi.ConvertType(out[3], new([]uint64)).(*[]uint64)

	return *outstruct, err

}

// GetPendingPayments is a free data retrieval call binding the contract method 0x1a4611ef.
//
// Solidity: function getPendingPayments((bytes32,string) _account, uint32 _maxCount) view returns(uint64 _nextUnconsumedPaymentId, uint64 _nextPaymentId, (string,bytes,uint128,bytes32)[] _payments, uint64[] _nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsSession) GetPendingPayments(_account WalletAccount, _maxCount uint32) (struct {
	NextUnconsumedPaymentId uint64
	NextPaymentId           uint64
	Payments                []ICspQueueQueuedPayment
	NullifiedPaymentIds     []uint64
}, error) {
	return _WalletPayments.Contract.GetPendingPayments(&_WalletPayments.CallOpts, _account, _maxCount)
}

// GetPendingPayments is a free data retrieval call binding the contract method 0x1a4611ef.
//
// Solidity: function getPendingPayments((bytes32,string) _account, uint32 _maxCount) view returns(uint64 _nextUnconsumedPaymentId, uint64 _nextPaymentId, (string,bytes,uint128,bytes32)[] _payments, uint64[] _nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsCallerSession) GetPendingPayments(_account WalletAccount, _maxCount uint32) (struct {
	NextUnconsumedPaymentId uint64
	NextPaymentId           uint64
	Payments                []ICspQueueQueuedPayment
	NullifiedPaymentIds     []uint64
}, error) {
	return _WalletPayments.Contract.GetPendingPayments(&_WalletPayments.CallOpts, _account, _maxCount)
}

// GetPendingResets is a free data retrieval call binding the contract method 0x807a0ade.
//
// Solidity: function getPendingResets((bytes32,string) _account) view returns((uint64,uint32)[] _pendingResets)
func (_WalletPayments *WalletPaymentsCaller) GetPendingResets(opts *bind.CallOpts, _account WalletAccount) ([]ICspInstructionsPendingReset, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getPendingResets", _account)

	if err != nil {
		return *new([]ICspInstructionsPendingReset), err
	}

	out0 := *abi.ConvertType(out[0], new([]ICspInstructionsPendingReset)).(*[]ICspInstructionsPendingReset)

	return out0, err

}

// GetPendingResets is a free data retrieval call binding the contract method 0x807a0ade.
//
// Solidity: function getPendingResets((bytes32,string) _account) view returns((uint64,uint32)[] _pendingResets)
func (_WalletPayments *WalletPaymentsSession) GetPendingResets(_account WalletAccount) ([]ICspInstructionsPendingReset, error) {
	return _WalletPayments.Contract.GetPendingResets(&_WalletPayments.CallOpts, _account)
}

// GetPendingResets is a free data retrieval call binding the contract method 0x807a0ade.
//
// Solidity: function getPendingResets((bytes32,string) _account) view returns((uint64,uint32)[] _pendingResets)
func (_WalletPayments *WalletPaymentsCallerSession) GetPendingResets(_account WalletAccount) ([]ICspInstructionsPendingReset, error) {
	return _WalletPayments.Contract.GetPendingResets(&_WalletPayments.CallOpts, _account)
}

// GetProjectBtcWalletParams is a free data retrieval call binding the contract method 0xa466c45f.
//
// Solidity: function getProjectBtcWalletParams(bytes32 _projectId) view returns((uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) _params)
func (_WalletPayments *WalletPaymentsCaller) GetProjectBtcWalletParams(opts *bind.CallOpts, _projectId [32]byte) (IBtcParamsBtcWalletParams, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getProjectBtcWalletParams", _projectId)

	if err != nil {
		return *new(IBtcParamsBtcWalletParams), err
	}

	out0 := *abi.ConvertType(out[0], new(IBtcParamsBtcWalletParams)).(*IBtcParamsBtcWalletParams)

	return out0, err

}

// GetProjectBtcWalletParams is a free data retrieval call binding the contract method 0xa466c45f.
//
// Solidity: function getProjectBtcWalletParams(bytes32 _projectId) view returns((uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) _params)
func (_WalletPayments *WalletPaymentsSession) GetProjectBtcWalletParams(_projectId [32]byte) (IBtcParamsBtcWalletParams, error) {
	return _WalletPayments.Contract.GetProjectBtcWalletParams(&_WalletPayments.CallOpts, _projectId)
}

// GetProjectBtcWalletParams is a free data retrieval call binding the contract method 0xa466c45f.
//
// Solidity: function getProjectBtcWalletParams(bytes32 _projectId) view returns((uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) _params)
func (_WalletPayments *WalletPaymentsCallerSession) GetProjectBtcWalletParams(_projectId [32]byte) (IBtcParamsBtcWalletParams, error) {
	return _WalletPayments.Contract.GetProjectBtcWalletParams(&_WalletPayments.CallOpts, _projectId)
}

// GetProjectFeeSchedule is a free data retrieval call binding the contract method 0x30d1bb93.
//
// Solidity: function getProjectFeeSchedule(bytes32 _projectId, bytes32 _sourceId) view returns((int16,uint16)[] _feeSchedule)
func (_WalletPayments *WalletPaymentsCaller) GetProjectFeeSchedule(opts *bind.CallOpts, _projectId [32]byte, _sourceId [32]byte) ([]FeeScheduleEntry, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getProjectFeeSchedule", _projectId, _sourceId)

	if err != nil {
		return *new([]FeeScheduleEntry), err
	}

	out0 := *abi.ConvertType(out[0], new([]FeeScheduleEntry)).(*[]FeeScheduleEntry)

	return out0, err

}

// GetProjectFeeSchedule is a free data retrieval call binding the contract method 0x30d1bb93.
//
// Solidity: function getProjectFeeSchedule(bytes32 _projectId, bytes32 _sourceId) view returns((int16,uint16)[] _feeSchedule)
func (_WalletPayments *WalletPaymentsSession) GetProjectFeeSchedule(_projectId [32]byte, _sourceId [32]byte) ([]FeeScheduleEntry, error) {
	return _WalletPayments.Contract.GetProjectFeeSchedule(&_WalletPayments.CallOpts, _projectId, _sourceId)
}

// GetProjectFeeSchedule is a free data retrieval call binding the contract method 0x30d1bb93.
//
// Solidity: function getProjectFeeSchedule(bytes32 _projectId, bytes32 _sourceId) view returns((int16,uint16)[] _feeSchedule)
func (_WalletPayments *WalletPaymentsCallerSession) GetProjectFeeSchedule(_projectId [32]byte, _sourceId [32]byte) ([]FeeScheduleEntry, error) {
	return _WalletPayments.Contract.GetProjectFeeSchedule(&_WalletPayments.CallOpts, _projectId, _sourceId)
}

// GetProjectProposers is a free data retrieval call binding the contract method 0xc07f32fe.
//
// Solidity: function getProjectProposers(bytes32 _projectId) view returns(address[] _proposers)
func (_WalletPayments *WalletPaymentsCaller) GetProjectProposers(opts *bind.CallOpts, _projectId [32]byte) ([]common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getProjectProposers", _projectId)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetProjectProposers is a free data retrieval call binding the contract method 0xc07f32fe.
//
// Solidity: function getProjectProposers(bytes32 _projectId) view returns(address[] _proposers)
func (_WalletPayments *WalletPaymentsSession) GetProjectProposers(_projectId [32]byte) ([]common.Address, error) {
	return _WalletPayments.Contract.GetProjectProposers(&_WalletPayments.CallOpts, _projectId)
}

// GetProjectProposers is a free data retrieval call binding the contract method 0xc07f32fe.
//
// Solidity: function getProjectProposers(bytes32 _projectId) view returns(address[] _proposers)
func (_WalletPayments *WalletPaymentsCallerSession) GetProjectProposers(_projectId [32]byte) ([]common.Address, error) {
	return _WalletPayments.Contract.GetProjectProposers(&_WalletPayments.CallOpts, _projectId)
}

// GetProposerUrl is a free data retrieval call binding the contract method 0x6cb39f40.
//
// Solidity: function getProposerUrl(address _proposer) view returns(string _url)
func (_WalletPayments *WalletPaymentsCaller) GetProposerUrl(opts *bind.CallOpts, _proposer common.Address) (string, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getProposerUrl", _proposer)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// GetProposerUrl is a free data retrieval call binding the contract method 0x6cb39f40.
//
// Solidity: function getProposerUrl(address _proposer) view returns(string _url)
func (_WalletPayments *WalletPaymentsSession) GetProposerUrl(_proposer common.Address) (string, error) {
	return _WalletPayments.Contract.GetProposerUrl(&_WalletPayments.CallOpts, _proposer)
}

// GetProposerUrl is a free data retrieval call binding the contract method 0x6cb39f40.
//
// Solidity: function getProposerUrl(address _proposer) view returns(string _url)
func (_WalletPayments *WalletPaymentsCallerSession) GetProposerUrl(_proposer common.Address) (string, error) {
	return _WalletPayments.Contract.GetProposerUrl(&_WalletPayments.CallOpts, _proposer)
}

// GetQueuedPayment is a free data retrieval call binding the contract method 0x532de34f.
//
// Solidity: function getQueuedPayment((bytes32,string) _account, uint64 _paymentId) view returns((string,bytes,uint128,bytes32) _payment)
func (_WalletPayments *WalletPaymentsCaller) GetQueuedPayment(opts *bind.CallOpts, _account WalletAccount, _paymentId uint64) (ICspQueueQueuedPayment, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getQueuedPayment", _account, _paymentId)

	if err != nil {
		return *new(ICspQueueQueuedPayment), err
	}

	out0 := *abi.ConvertType(out[0], new(ICspQueueQueuedPayment)).(*ICspQueueQueuedPayment)

	return out0, err

}

// GetQueuedPayment is a free data retrieval call binding the contract method 0x532de34f.
//
// Solidity: function getQueuedPayment((bytes32,string) _account, uint64 _paymentId) view returns((string,bytes,uint128,bytes32) _payment)
func (_WalletPayments *WalletPaymentsSession) GetQueuedPayment(_account WalletAccount, _paymentId uint64) (ICspQueueQueuedPayment, error) {
	return _WalletPayments.Contract.GetQueuedPayment(&_WalletPayments.CallOpts, _account, _paymentId)
}

// GetQueuedPayment is a free data retrieval call binding the contract method 0x532de34f.
//
// Solidity: function getQueuedPayment((bytes32,string) _account, uint64 _paymentId) view returns((string,bytes,uint128,bytes32) _payment)
func (_WalletPayments *WalletPaymentsCallerSession) GetQueuedPayment(_account WalletAccount, _paymentId uint64) (ICspQueueQueuedPayment, error) {
	return _WalletPayments.Contract.GetQueuedPayment(&_WalletPayments.CallOpts, _account, _paymentId)
}

// GetQueuedPayments is a free data retrieval call binding the contract method 0x7c94c2eb.
//
// Solidity: function getQueuedPayments((bytes32,string) _account, uint64 _fromPaymentId, uint32 _count) view returns((string,bytes,uint128,bytes32)[] _payments)
func (_WalletPayments *WalletPaymentsCaller) GetQueuedPayments(opts *bind.CallOpts, _account WalletAccount, _fromPaymentId uint64, _count uint32) ([]ICspQueueQueuedPayment, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getQueuedPayments", _account, _fromPaymentId, _count)

	if err != nil {
		return *new([]ICspQueueQueuedPayment), err
	}

	out0 := *abi.ConvertType(out[0], new([]ICspQueueQueuedPayment)).(*[]ICspQueueQueuedPayment)

	return out0, err

}

// GetQueuedPayments is a free data retrieval call binding the contract method 0x7c94c2eb.
//
// Solidity: function getQueuedPayments((bytes32,string) _account, uint64 _fromPaymentId, uint32 _count) view returns((string,bytes,uint128,bytes32)[] _payments)
func (_WalletPayments *WalletPaymentsSession) GetQueuedPayments(_account WalletAccount, _fromPaymentId uint64, _count uint32) ([]ICspQueueQueuedPayment, error) {
	return _WalletPayments.Contract.GetQueuedPayments(&_WalletPayments.CallOpts, _account, _fromPaymentId, _count)
}

// GetQueuedPayments is a free data retrieval call binding the contract method 0x7c94c2eb.
//
// Solidity: function getQueuedPayments((bytes32,string) _account, uint64 _fromPaymentId, uint32 _count) view returns((string,bytes,uint128,bytes32)[] _payments)
func (_WalletPayments *WalletPaymentsCallerSession) GetQueuedPayments(_account WalletAccount, _fromPaymentId uint64, _count uint32) ([]ICspQueueQueuedPayment, error) {
	return _WalletPayments.Contract.GetQueuedPayments(&_WalletPayments.CallOpts, _account, _fromPaymentId, _count)
}

// GetRegisteredSourceIds is a free data retrieval call binding the contract method 0xec02c8e0.
//
// Solidity: function getRegisteredSourceIds() view returns(bytes32[] _sourceIds)
func (_WalletPayments *WalletPaymentsCaller) GetRegisteredSourceIds(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getRegisteredSourceIds")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// GetRegisteredSourceIds is a free data retrieval call binding the contract method 0xec02c8e0.
//
// Solidity: function getRegisteredSourceIds() view returns(bytes32[] _sourceIds)
func (_WalletPayments *WalletPaymentsSession) GetRegisteredSourceIds() ([][32]byte, error) {
	return _WalletPayments.Contract.GetRegisteredSourceIds(&_WalletPayments.CallOpts)
}

// GetRegisteredSourceIds is a free data retrieval call binding the contract method 0xec02c8e0.
//
// Solidity: function getRegisteredSourceIds() view returns(bytes32[] _sourceIds)
func (_WalletPayments *WalletPaymentsCallerSession) GetRegisteredSourceIds() ([][32]byte, error) {
	return _WalletPayments.Contract.GetRegisteredSourceIds(&_WalletPayments.CallOpts)
}

// GetRequestSigningFee is a free data retrieval call binding the contract method 0x633f2f72.
//
// Solidity: function getRequestSigningFee((bytes32,string) _account, uint64 _id) view returns(uint256 _fee)
func (_WalletPayments *WalletPaymentsCaller) GetRequestSigningFee(opts *bind.CallOpts, _account WalletAccount, _id uint64) (*big.Int, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getRequestSigningFee", _account, _id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRequestSigningFee is a free data retrieval call binding the contract method 0x633f2f72.
//
// Solidity: function getRequestSigningFee((bytes32,string) _account, uint64 _id) view returns(uint256 _fee)
func (_WalletPayments *WalletPaymentsSession) GetRequestSigningFee(_account WalletAccount, _id uint64) (*big.Int, error) {
	return _WalletPayments.Contract.GetRequestSigningFee(&_WalletPayments.CallOpts, _account, _id)
}

// GetRequestSigningFee is a free data retrieval call binding the contract method 0x633f2f72.
//
// Solidity: function getRequestSigningFee((bytes32,string) _account, uint64 _id) view returns(uint256 _fee)
func (_WalletPayments *WalletPaymentsCallerSession) GetRequestSigningFee(_account WalletAccount, _id uint64) (*big.Int, error) {
	return _WalletPayments.Contract.GetRequestSigningFee(&_WalletPayments.CallOpts, _account, _id)
}

// GetSettledBatch is a free data retrieval call binding the contract method 0xa30e1509.
//
// Solidity: function getSettledBatch((bytes32,string) _account, uint64 _paymentId) view returns((uint64,uint64,uint64) _batch)
func (_WalletPayments *WalletPaymentsCaller) GetSettledBatch(opts *bind.CallOpts, _account WalletAccount, _paymentId uint64) (ICspQueueSettledBatch, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getSettledBatch", _account, _paymentId)

	if err != nil {
		return *new(ICspQueueSettledBatch), err
	}

	out0 := *abi.ConvertType(out[0], new(ICspQueueSettledBatch)).(*ICspQueueSettledBatch)

	return out0, err

}

// GetSettledBatch is a free data retrieval call binding the contract method 0xa30e1509.
//
// Solidity: function getSettledBatch((bytes32,string) _account, uint64 _paymentId) view returns((uint64,uint64,uint64) _batch)
func (_WalletPayments *WalletPaymentsSession) GetSettledBatch(_account WalletAccount, _paymentId uint64) (ICspQueueSettledBatch, error) {
	return _WalletPayments.Contract.GetSettledBatch(&_WalletPayments.CallOpts, _account, _paymentId)
}

// GetSettledBatch is a free data retrieval call binding the contract method 0xa30e1509.
//
// Solidity: function getSettledBatch((bytes32,string) _account, uint64 _paymentId) view returns((uint64,uint64,uint64) _batch)
func (_WalletPayments *WalletPaymentsCallerSession) GetSettledBatch(_account WalletAccount, _paymentId uint64) (ICspQueueSettledBatch, error) {
	return _WalletPayments.Contract.GetSettledBatch(&_WalletPayments.CallOpts, _account, _paymentId)
}

// GetSettlementCost is a free data retrieval call binding the contract method 0x52072400.
//
// Solidity: function getSettlementCost((bytes32,string) _account, uint64 _generation) view returns(uint256 _cost)
func (_WalletPayments *WalletPaymentsCaller) GetSettlementCost(opts *bind.CallOpts, _account WalletAccount, _generation uint64) (*big.Int, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getSettlementCost", _account, _generation)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSettlementCost is a free data retrieval call binding the contract method 0x52072400.
//
// Solidity: function getSettlementCost((bytes32,string) _account, uint64 _generation) view returns(uint256 _cost)
func (_WalletPayments *WalletPaymentsSession) GetSettlementCost(_account WalletAccount, _generation uint64) (*big.Int, error) {
	return _WalletPayments.Contract.GetSettlementCost(&_WalletPayments.CallOpts, _account, _generation)
}

// GetSettlementCost is a free data retrieval call binding the contract method 0x52072400.
//
// Solidity: function getSettlementCost((bytes32,string) _account, uint64 _generation) view returns(uint256 _cost)
func (_WalletPayments *WalletPaymentsCallerSession) GetSettlementCost(_account WalletAccount, _generation uint64) (*big.Int, error) {
	return _WalletPayments.Contract.GetSettlementCost(&_WalletPayments.CallOpts, _account, _generation)
}

// GetSourceConfig is a free data retrieval call binding the contract method 0x9a5b5cfd.
//
// Solidity: function getSourceConfig(bytes32 _sourceId) view returns((bytes32,bytes32,uint8,uint8,bool,bool,bool,bool) _source)
func (_WalletPayments *WalletPaymentsCaller) GetSourceConfig(opts *bind.CallOpts, _sourceId [32]byte) (ISourceConfigSource, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getSourceConfig", _sourceId)

	if err != nil {
		return *new(ISourceConfigSource), err
	}

	out0 := *abi.ConvertType(out[0], new(ISourceConfigSource)).(*ISourceConfigSource)

	return out0, err

}

// GetSourceConfig is a free data retrieval call binding the contract method 0x9a5b5cfd.
//
// Solidity: function getSourceConfig(bytes32 _sourceId) view returns((bytes32,bytes32,uint8,uint8,bool,bool,bool,bool) _source)
func (_WalletPayments *WalletPaymentsSession) GetSourceConfig(_sourceId [32]byte) (ISourceConfigSource, error) {
	return _WalletPayments.Contract.GetSourceConfig(&_WalletPayments.CallOpts, _sourceId)
}

// GetSourceConfig is a free data retrieval call binding the contract method 0x9a5b5cfd.
//
// Solidity: function getSourceConfig(bytes32 _sourceId) view returns((bytes32,bytes32,uint8,uint8,bool,bool,bool,bool) _source)
func (_WalletPayments *WalletPaymentsCallerSession) GetSourceConfig(_sourceId [32]byte) (ISourceConfigSource, error) {
	return _WalletPayments.Contract.GetSourceConfig(&_WalletPayments.CallOpts, _sourceId)
}

// GetWalletAccounts is a free data retrieval call binding the contract method 0xbd0b152c.
//
// Solidity: function getWalletAccounts(address _walletRegistry, bytes32 _walletId) view returns((bytes32,string)[] _walletAccounts)
func (_WalletPayments *WalletPaymentsCaller) GetWalletAccounts(opts *bind.CallOpts, _walletRegistry common.Address, _walletId [32]byte) ([]WalletAccount, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getWalletAccounts", _walletRegistry, _walletId)

	if err != nil {
		return *new([]WalletAccount), err
	}

	out0 := *abi.ConvertType(out[0], new([]WalletAccount)).(*[]WalletAccount)

	return out0, err

}

// GetWalletAccounts is a free data retrieval call binding the contract method 0xbd0b152c.
//
// Solidity: function getWalletAccounts(address _walletRegistry, bytes32 _walletId) view returns((bytes32,string)[] _walletAccounts)
func (_WalletPayments *WalletPaymentsSession) GetWalletAccounts(_walletRegistry common.Address, _walletId [32]byte) ([]WalletAccount, error) {
	return _WalletPayments.Contract.GetWalletAccounts(&_WalletPayments.CallOpts, _walletRegistry, _walletId)
}

// GetWalletAccounts is a free data retrieval call binding the contract method 0xbd0b152c.
//
// Solidity: function getWalletAccounts(address _walletRegistry, bytes32 _walletId) view returns((bytes32,string)[] _walletAccounts)
func (_WalletPayments *WalletPaymentsCallerSession) GetWalletAccounts(_walletRegistry common.Address, _walletId [32]byte) ([]WalletAccount, error) {
	return _WalletPayments.Contract.GetWalletAccounts(&_WalletPayments.CallOpts, _walletRegistry, _walletId)
}

// GetWalletId is a free data retrieval call binding the contract method 0x5623b3f5.
//
// Solidity: function getWalletId((bytes32,string) _account) view returns(bytes32 _walletId)
func (_WalletPayments *WalletPaymentsCaller) GetWalletId(opts *bind.CallOpts, _account WalletAccount) ([32]byte, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getWalletId", _account)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetWalletId is a free data retrieval call binding the contract method 0x5623b3f5.
//
// Solidity: function getWalletId((bytes32,string) _account) view returns(bytes32 _walletId)
func (_WalletPayments *WalletPaymentsSession) GetWalletId(_account WalletAccount) ([32]byte, error) {
	return _WalletPayments.Contract.GetWalletId(&_WalletPayments.CallOpts, _account)
}

// GetWalletId is a free data retrieval call binding the contract method 0x5623b3f5.
//
// Solidity: function getWalletId((bytes32,string) _account) view returns(bytes32 _walletId)
func (_WalletPayments *WalletPaymentsCallerSession) GetWalletId(_account WalletAccount) ([32]byte, error) {
	return _WalletPayments.Contract.GetWalletId(&_WalletPayments.CallOpts, _account)
}

// GetWalletRegistry is a free data retrieval call binding the contract method 0x454e7714.
//
// Solidity: function getWalletRegistry((bytes32,string) _account) view returns(address _walletRegistry)
func (_WalletPayments *WalletPaymentsCaller) GetWalletRegistry(opts *bind.CallOpts, _account WalletAccount) (common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getWalletRegistry", _account)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetWalletRegistry is a free data retrieval call binding the contract method 0x454e7714.
//
// Solidity: function getWalletRegistry((bytes32,string) _account) view returns(address _walletRegistry)
func (_WalletPayments *WalletPaymentsSession) GetWalletRegistry(_account WalletAccount) (common.Address, error) {
	return _WalletPayments.Contract.GetWalletRegistry(&_WalletPayments.CallOpts, _account)
}

// GetWalletRegistry is a free data retrieval call binding the contract method 0x454e7714.
//
// Solidity: function getWalletRegistry((bytes32,string) _account) view returns(address _walletRegistry)
func (_WalletPayments *WalletPaymentsCallerSession) GetWalletRegistry(_account WalletAccount) (common.Address, error) {
	return _WalletPayments.Contract.GetWalletRegistry(&_WalletPayments.CallOpts, _account)
}

// GetWalletRegistryKind is a free data retrieval call binding the contract method 0xfcd97026.
//
// Solidity: function getWalletRegistryKind(address _registry) view returns(uint8 _kind)
func (_WalletPayments *WalletPaymentsCaller) GetWalletRegistryKind(opts *bind.CallOpts, _registry common.Address) (uint8, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getWalletRegistryKind", _registry)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// GetWalletRegistryKind is a free data retrieval call binding the contract method 0xfcd97026.
//
// Solidity: function getWalletRegistryKind(address _registry) view returns(uint8 _kind)
func (_WalletPayments *WalletPaymentsSession) GetWalletRegistryKind(_registry common.Address) (uint8, error) {
	return _WalletPayments.Contract.GetWalletRegistryKind(&_WalletPayments.CallOpts, _registry)
}

// GetWalletRegistryKind is a free data retrieval call binding the contract method 0xfcd97026.
//
// Solidity: function getWalletRegistryKind(address _registry) view returns(uint8 _kind)
func (_WalletPayments *WalletPaymentsCallerSession) GetWalletRegistryKind(_registry common.Address) (uint8, error) {
	return _WalletPayments.Contract.GetWalletRegistryKind(&_WalletPayments.CallOpts, _registry)
}

// GetXrpEscrow is a free data retrieval call binding the contract method 0xf38a8837.
//
// Solidity: function getXrpEscrow((bytes32,string) _account, uint64 _paymentId) view returns((bytes32,uint256,uint64,bytes,string,bool) _terms)
func (_WalletPayments *WalletPaymentsCaller) GetXrpEscrow(opts *bind.CallOpts, _account WalletAccount, _paymentId uint64) (IXrpEscrowsXrpEscrowTerms, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "getXrpEscrow", _account, _paymentId)

	if err != nil {
		return *new(IXrpEscrowsXrpEscrowTerms), err
	}

	out0 := *abi.ConvertType(out[0], new(IXrpEscrowsXrpEscrowTerms)).(*IXrpEscrowsXrpEscrowTerms)

	return out0, err

}

// GetXrpEscrow is a free data retrieval call binding the contract method 0xf38a8837.
//
// Solidity: function getXrpEscrow((bytes32,string) _account, uint64 _paymentId) view returns((bytes32,uint256,uint64,bytes,string,bool) _terms)
func (_WalletPayments *WalletPaymentsSession) GetXrpEscrow(_account WalletAccount, _paymentId uint64) (IXrpEscrowsXrpEscrowTerms, error) {
	return _WalletPayments.Contract.GetXrpEscrow(&_WalletPayments.CallOpts, _account, _paymentId)
}

// GetXrpEscrow is a free data retrieval call binding the contract method 0xf38a8837.
//
// Solidity: function getXrpEscrow((bytes32,string) _account, uint64 _paymentId) view returns((bytes32,uint256,uint64,bytes,string,bool) _terms)
func (_WalletPayments *WalletPaymentsCallerSession) GetXrpEscrow(_account WalletAccount, _paymentId uint64) (IXrpEscrowsXrpEscrowTerms, error) {
	return _WalletPayments.Contract.GetXrpEscrow(&_WalletPayments.CallOpts, _account, _paymentId)
}

// Governance is a free data retrieval call binding the contract method 0x5aa6e675.
//
// Solidity: function governance() view returns(address)
func (_WalletPayments *WalletPaymentsCaller) Governance(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "governance")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Governance is a free data retrieval call binding the contract method 0x5aa6e675.
//
// Solidity: function governance() view returns(address)
func (_WalletPayments *WalletPaymentsSession) Governance() (common.Address, error) {
	return _WalletPayments.Contract.Governance(&_WalletPayments.CallOpts)
}

// Governance is a free data retrieval call binding the contract method 0x5aa6e675.
//
// Solidity: function governance() view returns(address)
func (_WalletPayments *WalletPaymentsCallerSession) Governance() (common.Address, error) {
	return _WalletPayments.Contract.Governance(&_WalletPayments.CallOpts)
}

// GovernanceSettings is a free data retrieval call binding the contract method 0x62354e03.
//
// Solidity: function governanceSettings() view returns(address)
func (_WalletPayments *WalletPaymentsCaller) GovernanceSettings(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "governanceSettings")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GovernanceSettings is a free data retrieval call binding the contract method 0x62354e03.
//
// Solidity: function governanceSettings() view returns(address)
func (_WalletPayments *WalletPaymentsSession) GovernanceSettings() (common.Address, error) {
	return _WalletPayments.Contract.GovernanceSettings(&_WalletPayments.CallOpts)
}

// GovernanceSettings is a free data retrieval call binding the contract method 0x62354e03.
//
// Solidity: function governanceSettings() view returns(address)
func (_WalletPayments *WalletPaymentsCallerSession) GovernanceSettings() (common.Address, error) {
	return _WalletPayments.Contract.GovernanceSettings(&_WalletPayments.CallOpts)
}

// IsAllowedProposer is a free data retrieval call binding the contract method 0x41cac86b.
//
// Solidity: function isAllowedProposer((bytes32,string) _account, address _proposer) view returns(bool)
func (_WalletPayments *WalletPaymentsCaller) IsAllowedProposer(opts *bind.CallOpts, _account WalletAccount, _proposer common.Address) (bool, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "isAllowedProposer", _account, _proposer)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAllowedProposer is a free data retrieval call binding the contract method 0x41cac86b.
//
// Solidity: function isAllowedProposer((bytes32,string) _account, address _proposer) view returns(bool)
func (_WalletPayments *WalletPaymentsSession) IsAllowedProposer(_account WalletAccount, _proposer common.Address) (bool, error) {
	return _WalletPayments.Contract.IsAllowedProposer(&_WalletPayments.CallOpts, _account, _proposer)
}

// IsAllowedProposer is a free data retrieval call binding the contract method 0x41cac86b.
//
// Solidity: function isAllowedProposer((bytes32,string) _account, address _proposer) view returns(bool)
func (_WalletPayments *WalletPaymentsCallerSession) IsAllowedProposer(_account WalletAccount, _proposer common.Address) (bool, error) {
	return _WalletPayments.Contract.IsAllowedProposer(&_WalletPayments.CallOpts, _account, _proposer)
}

// IsExecutor is a free data retrieval call binding the contract method 0xdebfda30.
//
// Solidity: function isExecutor(address _address) view returns(bool)
func (_WalletPayments *WalletPaymentsCaller) IsExecutor(opts *bind.CallOpts, _address common.Address) (bool, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "isExecutor", _address)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsExecutor is a free data retrieval call binding the contract method 0xdebfda30.
//
// Solidity: function isExecutor(address _address) view returns(bool)
func (_WalletPayments *WalletPaymentsSession) IsExecutor(_address common.Address) (bool, error) {
	return _WalletPayments.Contract.IsExecutor(&_WalletPayments.CallOpts, _address)
}

// IsExecutor is a free data retrieval call binding the contract method 0xdebfda30.
//
// Solidity: function isExecutor(address _address) view returns(bool)
func (_WalletPayments *WalletPaymentsCallerSession) IsExecutor(_address common.Address) (bool, error) {
	return _WalletPayments.Contract.IsExecutor(&_WalletPayments.CallOpts, _address)
}

// IsSameAddress is a free data retrieval call binding the contract method 0xc5adea9f.
//
// Solidity: function isSameAddress(bytes32 _sourceId, string _address, string _otherAddress) view returns(bool _same)
func (_WalletPayments *WalletPaymentsCaller) IsSameAddress(opts *bind.CallOpts, _sourceId [32]byte, _address string, _otherAddress string) (bool, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "isSameAddress", _sourceId, _address, _otherAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsSameAddress is a free data retrieval call binding the contract method 0xc5adea9f.
//
// Solidity: function isSameAddress(bytes32 _sourceId, string _address, string _otherAddress) view returns(bool _same)
func (_WalletPayments *WalletPaymentsSession) IsSameAddress(_sourceId [32]byte, _address string, _otherAddress string) (bool, error) {
	return _WalletPayments.Contract.IsSameAddress(&_WalletPayments.CallOpts, _sourceId, _address, _otherAddress)
}

// IsSameAddress is a free data retrieval call binding the contract method 0xc5adea9f.
//
// Solidity: function isSameAddress(bytes32 _sourceId, string _address, string _otherAddress) view returns(bool _same)
func (_WalletPayments *WalletPaymentsCallerSession) IsSameAddress(_sourceId [32]byte, _address string, _otherAddress string) (bool, error) {
	return _WalletPayments.Contract.IsSameAddress(&_WalletPayments.CallOpts, _sourceId, _address, _otherAddress)
}

// IsSourceEnabled is a free data retrieval call binding the contract method 0xf6d2abbb.
//
// Solidity: function isSourceEnabled(bytes32 _sourceId) view returns(bool _enabled)
func (_WalletPayments *WalletPaymentsCaller) IsSourceEnabled(opts *bind.CallOpts, _sourceId [32]byte) (bool, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "isSourceEnabled", _sourceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsSourceEnabled is a free data retrieval call binding the contract method 0xf6d2abbb.
//
// Solidity: function isSourceEnabled(bytes32 _sourceId) view returns(bool _enabled)
func (_WalletPayments *WalletPaymentsSession) IsSourceEnabled(_sourceId [32]byte) (bool, error) {
	return _WalletPayments.Contract.IsSourceEnabled(&_WalletPayments.CallOpts, _sourceId)
}

// IsSourceEnabled is a free data retrieval call binding the contract method 0xf6d2abbb.
//
// Solidity: function isSourceEnabled(bytes32 _sourceId) view returns(bool _enabled)
func (_WalletPayments *WalletPaymentsCallerSession) IsSourceEnabled(_sourceId [32]byte) (bool, error) {
	return _WalletPayments.Contract.IsSourceEnabled(&_WalletPayments.CallOpts, _sourceId)
}

// IsSourceRegistered is a free data retrieval call binding the contract method 0x6848bfa4.
//
// Solidity: function isSourceRegistered(bytes32 _sourceId) view returns(bool _registered)
func (_WalletPayments *WalletPaymentsCaller) IsSourceRegistered(opts *bind.CallOpts, _sourceId [32]byte) (bool, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "isSourceRegistered", _sourceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsSourceRegistered is a free data retrieval call binding the contract method 0x6848bfa4.
//
// Solidity: function isSourceRegistered(bytes32 _sourceId) view returns(bool _registered)
func (_WalletPayments *WalletPaymentsSession) IsSourceRegistered(_sourceId [32]byte) (bool, error) {
	return _WalletPayments.Contract.IsSourceRegistered(&_WalletPayments.CallOpts, _sourceId)
}

// IsSourceRegistered is a free data retrieval call binding the contract method 0x6848bfa4.
//
// Solidity: function isSourceRegistered(bytes32 _sourceId) view returns(bool _registered)
func (_WalletPayments *WalletPaymentsCallerSession) IsSourceRegistered(_sourceId [32]byte) (bool, error) {
	return _WalletPayments.Contract.IsSourceRegistered(&_WalletPayments.CallOpts, _sourceId)
}

// IsValidAddress is a free data retrieval call binding the contract method 0xdebecae8.
//
// Solidity: function isValidAddress(bytes32 _sourceId, string _address) view returns(bool _valid)
func (_WalletPayments *WalletPaymentsCaller) IsValidAddress(opts *bind.CallOpts, _sourceId [32]byte, _address string) (bool, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "isValidAddress", _sourceId, _address)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsValidAddress is a free data retrieval call binding the contract method 0xdebecae8.
//
// Solidity: function isValidAddress(bytes32 _sourceId, string _address) view returns(bool _valid)
func (_WalletPayments *WalletPaymentsSession) IsValidAddress(_sourceId [32]byte, _address string) (bool, error) {
	return _WalletPayments.Contract.IsValidAddress(&_WalletPayments.CallOpts, _sourceId, _address)
}

// IsValidAddress is a free data retrieval call binding the contract method 0xdebecae8.
//
// Solidity: function isValidAddress(bytes32 _sourceId, string _address) view returns(bool _valid)
func (_WalletPayments *WalletPaymentsCallerSession) IsValidAddress(_sourceId [32]byte, _address string) (bool, error) {
	return _WalletPayments.Contract.IsValidAddress(&_WalletPayments.CallOpts, _sourceId, _address)
}

// ProductionMode is a free data retrieval call binding the contract method 0xe17f212e.
//
// Solidity: function productionMode() view returns(bool)
func (_WalletPayments *WalletPaymentsCaller) ProductionMode(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "productionMode")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ProductionMode is a free data retrieval call binding the contract method 0xe17f212e.
//
// Solidity: function productionMode() view returns(bool)
func (_WalletPayments *WalletPaymentsSession) ProductionMode() (bool, error) {
	return _WalletPayments.Contract.ProductionMode(&_WalletPayments.CallOpts)
}

// ProductionMode is a free data retrieval call binding the contract method 0xe17f212e.
//
// Solidity: function productionMode() view returns(bool)
func (_WalletPayments *WalletPaymentsCallerSession) ProductionMode() (bool, error) {
	return _WalletPayments.Contract.ProductionMode(&_WalletPayments.CallOpts)
}

// RewardManager is a free data retrieval call binding the contract method 0x0f4ef8a6.
//
// Solidity: function rewardManager() view returns(address)
func (_WalletPayments *WalletPaymentsCaller) RewardManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "rewardManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RewardManager is a free data retrieval call binding the contract method 0x0f4ef8a6.
//
// Solidity: function rewardManager() view returns(address)
func (_WalletPayments *WalletPaymentsSession) RewardManager() (common.Address, error) {
	return _WalletPayments.Contract.RewardManager(&_WalletPayments.CallOpts)
}

// RewardManager is a free data retrieval call binding the contract method 0x0f4ef8a6.
//
// Solidity: function rewardManager() view returns(address)
func (_WalletPayments *WalletPaymentsCallerSession) RewardManager() (common.Address, error) {
	return _WalletPayments.Contract.RewardManager(&_WalletPayments.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_WalletPayments *WalletPaymentsCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_WalletPayments *WalletPaymentsSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _WalletPayments.Contract.SupportsInterface(&_WalletPayments.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_WalletPayments *WalletPaymentsCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _WalletPayments.Contract.SupportsInterface(&_WalletPayments.CallOpts, interfaceId)
}

// ValidateAndEncodeFeeSchedule is a free data retrieval call binding the contract method 0x51f07fea.
//
// Solidity: function validateAndEncodeFeeSchedule(bytes32 _sourceId, (int16,uint16)[] _feeSchedule) view returns(bytes _encodedSchedule)
func (_WalletPayments *WalletPaymentsCaller) ValidateAndEncodeFeeSchedule(opts *bind.CallOpts, _sourceId [32]byte, _feeSchedule []FeeScheduleEntry) ([]byte, error) {
	var out []interface{}
	err := _WalletPayments.contract.Call(opts, &out, "validateAndEncodeFeeSchedule", _sourceId, _feeSchedule)

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// ValidateAndEncodeFeeSchedule is a free data retrieval call binding the contract method 0x51f07fea.
//
// Solidity: function validateAndEncodeFeeSchedule(bytes32 _sourceId, (int16,uint16)[] _feeSchedule) view returns(bytes _encodedSchedule)
func (_WalletPayments *WalletPaymentsSession) ValidateAndEncodeFeeSchedule(_sourceId [32]byte, _feeSchedule []FeeScheduleEntry) ([]byte, error) {
	return _WalletPayments.Contract.ValidateAndEncodeFeeSchedule(&_WalletPayments.CallOpts, _sourceId, _feeSchedule)
}

// ValidateAndEncodeFeeSchedule is a free data retrieval call binding the contract method 0x51f07fea.
//
// Solidity: function validateAndEncodeFeeSchedule(bytes32 _sourceId, (int16,uint16)[] _feeSchedule) view returns(bytes _encodedSchedule)
func (_WalletPayments *WalletPaymentsCallerSession) ValidateAndEncodeFeeSchedule(_sourceId [32]byte, _feeSchedule []FeeScheduleEntry) ([]byte, error) {
	return _WalletPayments.Contract.ValidateAndEncodeFeeSchedule(&_WalletPayments.CallOpts, _sourceId, _feeSchedule)
}

// AddAnchors is a paid mutator transaction binding the contract method 0xa732c4f4.
//
// Solidity: function addAnchors(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(uint32,bytes[],uint64,(bytes32,uint32)[]),(uint8,string,string)) _proof) returns()
func (_WalletPayments *WalletPaymentsTransactor) AddAnchors(opts *bind.TransactOpts, _proof IBtcAccountConfiguredProof) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "addAnchors", _proof)
}

// AddAnchors is a paid mutator transaction binding the contract method 0xa732c4f4.
//
// Solidity: function addAnchors(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(uint32,bytes[],uint64,(bytes32,uint32)[]),(uint8,string,string)) _proof) returns()
func (_WalletPayments *WalletPaymentsSession) AddAnchors(_proof IBtcAccountConfiguredProof) (*types.Transaction, error) {
	return _WalletPayments.Contract.AddAnchors(&_WalletPayments.TransactOpts, _proof)
}

// AddAnchors is a paid mutator transaction binding the contract method 0xa732c4f4.
//
// Solidity: function addAnchors(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(uint32,bytes[],uint64,(bytes32,uint32)[]),(uint8,string,string)) _proof) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) AddAnchors(_proof IBtcAccountConfiguredProof) (*types.Transaction, error) {
	return _WalletPayments.Contract.AddAnchors(&_WalletPayments.TransactOpts, _proof)
}

// AddBtcAccount is a paid mutator transaction binding the contract method 0x54617c1d.
//
// Solidity: function addBtcAccount(address _walletRegistry, bytes32 _walletId, ((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(uint32,bytes[],uint64,(bytes32,uint32)[]),(uint8,string,string)) _proof, address _authorizationAddress) returns()
func (_WalletPayments *WalletPaymentsTransactor) AddBtcAccount(opts *bind.TransactOpts, _walletRegistry common.Address, _walletId [32]byte, _proof IBtcAccountConfiguredProof, _authorizationAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "addBtcAccount", _walletRegistry, _walletId, _proof, _authorizationAddress)
}

// AddBtcAccount is a paid mutator transaction binding the contract method 0x54617c1d.
//
// Solidity: function addBtcAccount(address _walletRegistry, bytes32 _walletId, ((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(uint32,bytes[],uint64,(bytes32,uint32)[]),(uint8,string,string)) _proof, address _authorizationAddress) returns()
func (_WalletPayments *WalletPaymentsSession) AddBtcAccount(_walletRegistry common.Address, _walletId [32]byte, _proof IBtcAccountConfiguredProof, _authorizationAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.AddBtcAccount(&_WalletPayments.TransactOpts, _walletRegistry, _walletId, _proof, _authorizationAddress)
}

// AddBtcAccount is a paid mutator transaction binding the contract method 0x54617c1d.
//
// Solidity: function addBtcAccount(address _walletRegistry, bytes32 _walletId, ((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(uint32,bytes[],uint64,(bytes32,uint32)[]),(uint8,string,string)) _proof, address _authorizationAddress) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) AddBtcAccount(_walletRegistry common.Address, _walletId [32]byte, _proof IBtcAccountConfiguredProof, _authorizationAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.AddBtcAccount(&_WalletPayments.TransactOpts, _walletRegistry, _walletId, _proof, _authorizationAddress)
}

// AddDefaultProposers is a paid mutator transaction binding the contract method 0x243a3f51.
//
// Solidity: function addDefaultProposers(bytes32 _sourceId, address[] _proposers) returns()
func (_WalletPayments *WalletPaymentsTransactor) AddDefaultProposers(opts *bind.TransactOpts, _sourceId [32]byte, _proposers []common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "addDefaultProposers", _sourceId, _proposers)
}

// AddDefaultProposers is a paid mutator transaction binding the contract method 0x243a3f51.
//
// Solidity: function addDefaultProposers(bytes32 _sourceId, address[] _proposers) returns()
func (_WalletPayments *WalletPaymentsSession) AddDefaultProposers(_sourceId [32]byte, _proposers []common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.AddDefaultProposers(&_WalletPayments.TransactOpts, _sourceId, _proposers)
}

// AddDefaultProposers is a paid mutator transaction binding the contract method 0x243a3f51.
//
// Solidity: function addDefaultProposers(bytes32 _sourceId, address[] _proposers) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) AddDefaultProposers(_sourceId [32]byte, _proposers []common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.AddDefaultProposers(&_WalletPayments.TransactOpts, _sourceId, _proposers)
}

// AddNativeNonceAccount is a paid mutator transaction binding the contract method 0xb9820a1e.
//
// Solidity: function addNativeNonceAccount(address _walletRegistry, bytes32 _walletId, ((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(string,bytes[],uint64),(uint8,uint64)) _proof, address _authorizationAddress) returns()
func (_WalletPayments *WalletPaymentsTransactor) AddNativeNonceAccount(opts *bind.TransactOpts, _walletRegistry common.Address, _walletId [32]byte, _proof INativeNonceAccountConfiguredProof, _authorizationAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "addNativeNonceAccount", _walletRegistry, _walletId, _proof, _authorizationAddress)
}

// AddNativeNonceAccount is a paid mutator transaction binding the contract method 0xb9820a1e.
//
// Solidity: function addNativeNonceAccount(address _walletRegistry, bytes32 _walletId, ((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(string,bytes[],uint64),(uint8,uint64)) _proof, address _authorizationAddress) returns()
func (_WalletPayments *WalletPaymentsSession) AddNativeNonceAccount(_walletRegistry common.Address, _walletId [32]byte, _proof INativeNonceAccountConfiguredProof, _authorizationAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.AddNativeNonceAccount(&_WalletPayments.TransactOpts, _walletRegistry, _walletId, _proof, _authorizationAddress)
}

// AddNativeNonceAccount is a paid mutator transaction binding the contract method 0xb9820a1e.
//
// Solidity: function addNativeNonceAccount(address _walletRegistry, bytes32 _walletId, ((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(string,bytes[],uint64),(uint8,uint64)) _proof, address _authorizationAddress) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) AddNativeNonceAccount(_walletRegistry common.Address, _walletId [32]byte, _proof INativeNonceAccountConfiguredProof, _authorizationAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.AddNativeNonceAccount(&_WalletPayments.TransactOpts, _walletRegistry, _walletId, _proof, _authorizationAddress)
}

// CancelGovernanceCall is a paid mutator transaction binding the contract method 0x16fc2f6d.
//
// Solidity: function cancelGovernanceCall(bytes _encodedCall) returns()
func (_WalletPayments *WalletPaymentsTransactor) CancelGovernanceCall(opts *bind.TransactOpts, _encodedCall []byte) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "cancelGovernanceCall", _encodedCall)
}

// CancelGovernanceCall is a paid mutator transaction binding the contract method 0x16fc2f6d.
//
// Solidity: function cancelGovernanceCall(bytes _encodedCall) returns()
func (_WalletPayments *WalletPaymentsSession) CancelGovernanceCall(_encodedCall []byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.CancelGovernanceCall(&_WalletPayments.TransactOpts, _encodedCall)
}

// CancelGovernanceCall is a paid mutator transaction binding the contract method 0x16fc2f6d.
//
// Solidity: function cancelGovernanceCall(bytes _encodedCall) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) CancelGovernanceCall(_encodedCall []byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.CancelGovernanceCall(&_WalletPayments.TransactOpts, _encodedCall)
}

// ClearAccountBtcWalletParams is a paid mutator transaction binding the contract method 0x98226012.
//
// Solidity: function clearAccountBtcWalletParams((bytes32,string) _account) returns()
func (_WalletPayments *WalletPaymentsTransactor) ClearAccountBtcWalletParams(opts *bind.TransactOpts, _account WalletAccount) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "clearAccountBtcWalletParams", _account)
}

// ClearAccountBtcWalletParams is a paid mutator transaction binding the contract method 0x98226012.
//
// Solidity: function clearAccountBtcWalletParams((bytes32,string) _account) returns()
func (_WalletPayments *WalletPaymentsSession) ClearAccountBtcWalletParams(_account WalletAccount) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearAccountBtcWalletParams(&_WalletPayments.TransactOpts, _account)
}

// ClearAccountBtcWalletParams is a paid mutator transaction binding the contract method 0x98226012.
//
// Solidity: function clearAccountBtcWalletParams((bytes32,string) _account) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) ClearAccountBtcWalletParams(_account WalletAccount) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearAccountBtcWalletParams(&_WalletPayments.TransactOpts, _account)
}

// ClearAccountFeeSchedule is a paid mutator transaction binding the contract method 0xf7443f84.
//
// Solidity: function clearAccountFeeSchedule((bytes32,string) _account) returns()
func (_WalletPayments *WalletPaymentsTransactor) ClearAccountFeeSchedule(opts *bind.TransactOpts, _account WalletAccount) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "clearAccountFeeSchedule", _account)
}

// ClearAccountFeeSchedule is a paid mutator transaction binding the contract method 0xf7443f84.
//
// Solidity: function clearAccountFeeSchedule((bytes32,string) _account) returns()
func (_WalletPayments *WalletPaymentsSession) ClearAccountFeeSchedule(_account WalletAccount) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearAccountFeeSchedule(&_WalletPayments.TransactOpts, _account)
}

// ClearAccountFeeSchedule is a paid mutator transaction binding the contract method 0xf7443f84.
//
// Solidity: function clearAccountFeeSchedule((bytes32,string) _account) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) ClearAccountFeeSchedule(_account WalletAccount) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearAccountFeeSchedule(&_WalletPayments.TransactOpts, _account)
}

// ClearAccountProposers is a paid mutator transaction binding the contract method 0x8647b67b.
//
// Solidity: function clearAccountProposers((bytes32,string) _account) returns()
func (_WalletPayments *WalletPaymentsTransactor) ClearAccountProposers(opts *bind.TransactOpts, _account WalletAccount) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "clearAccountProposers", _account)
}

// ClearAccountProposers is a paid mutator transaction binding the contract method 0x8647b67b.
//
// Solidity: function clearAccountProposers((bytes32,string) _account) returns()
func (_WalletPayments *WalletPaymentsSession) ClearAccountProposers(_account WalletAccount) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearAccountProposers(&_WalletPayments.TransactOpts, _account)
}

// ClearAccountProposers is a paid mutator transaction binding the contract method 0x8647b67b.
//
// Solidity: function clearAccountProposers((bytes32,string) _account) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) ClearAccountProposers(_account WalletAccount) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearAccountProposers(&_WalletPayments.TransactOpts, _account)
}

// ClearFeeScheduleLimits is a paid mutator transaction binding the contract method 0xb3e90c91.
//
// Solidity: function clearFeeScheduleLimits(bytes32[] _sourceIds) returns()
func (_WalletPayments *WalletPaymentsTransactor) ClearFeeScheduleLimits(opts *bind.TransactOpts, _sourceIds [][32]byte) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "clearFeeScheduleLimits", _sourceIds)
}

// ClearFeeScheduleLimits is a paid mutator transaction binding the contract method 0xb3e90c91.
//
// Solidity: function clearFeeScheduleLimits(bytes32[] _sourceIds) returns()
func (_WalletPayments *WalletPaymentsSession) ClearFeeScheduleLimits(_sourceIds [][32]byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearFeeScheduleLimits(&_WalletPayments.TransactOpts, _sourceIds)
}

// ClearFeeScheduleLimits is a paid mutator transaction binding the contract method 0xb3e90c91.
//
// Solidity: function clearFeeScheduleLimits(bytes32[] _sourceIds) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) ClearFeeScheduleLimits(_sourceIds [][32]byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearFeeScheduleLimits(&_WalletPayments.TransactOpts, _sourceIds)
}

// ClearProjectBtcWalletParams is a paid mutator transaction binding the contract method 0x50e3d878.
//
// Solidity: function clearProjectBtcWalletParams(bytes32 _projectId) returns()
func (_WalletPayments *WalletPaymentsTransactor) ClearProjectBtcWalletParams(opts *bind.TransactOpts, _projectId [32]byte) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "clearProjectBtcWalletParams", _projectId)
}

// ClearProjectBtcWalletParams is a paid mutator transaction binding the contract method 0x50e3d878.
//
// Solidity: function clearProjectBtcWalletParams(bytes32 _projectId) returns()
func (_WalletPayments *WalletPaymentsSession) ClearProjectBtcWalletParams(_projectId [32]byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearProjectBtcWalletParams(&_WalletPayments.TransactOpts, _projectId)
}

// ClearProjectBtcWalletParams is a paid mutator transaction binding the contract method 0x50e3d878.
//
// Solidity: function clearProjectBtcWalletParams(bytes32 _projectId) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) ClearProjectBtcWalletParams(_projectId [32]byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearProjectBtcWalletParams(&_WalletPayments.TransactOpts, _projectId)
}

// ClearProjectFeeSchedule is a paid mutator transaction binding the contract method 0x7aecd6f7.
//
// Solidity: function clearProjectFeeSchedule(bytes32 _projectId, bytes32 _sourceId) returns()
func (_WalletPayments *WalletPaymentsTransactor) ClearProjectFeeSchedule(opts *bind.TransactOpts, _projectId [32]byte, _sourceId [32]byte) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "clearProjectFeeSchedule", _projectId, _sourceId)
}

// ClearProjectFeeSchedule is a paid mutator transaction binding the contract method 0x7aecd6f7.
//
// Solidity: function clearProjectFeeSchedule(bytes32 _projectId, bytes32 _sourceId) returns()
func (_WalletPayments *WalletPaymentsSession) ClearProjectFeeSchedule(_projectId [32]byte, _sourceId [32]byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearProjectFeeSchedule(&_WalletPayments.TransactOpts, _projectId, _sourceId)
}

// ClearProjectFeeSchedule is a paid mutator transaction binding the contract method 0x7aecd6f7.
//
// Solidity: function clearProjectFeeSchedule(bytes32 _projectId, bytes32 _sourceId) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) ClearProjectFeeSchedule(_projectId [32]byte, _sourceId [32]byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearProjectFeeSchedule(&_WalletPayments.TransactOpts, _projectId, _sourceId)
}

// ClearProjectProposers is a paid mutator transaction binding the contract method 0xac2aedfd.
//
// Solidity: function clearProjectProposers(bytes32 _projectId) returns()
func (_WalletPayments *WalletPaymentsTransactor) ClearProjectProposers(opts *bind.TransactOpts, _projectId [32]byte) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "clearProjectProposers", _projectId)
}

// ClearProjectProposers is a paid mutator transaction binding the contract method 0xac2aedfd.
//
// Solidity: function clearProjectProposers(bytes32 _projectId) returns()
func (_WalletPayments *WalletPaymentsSession) ClearProjectProposers(_projectId [32]byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearProjectProposers(&_WalletPayments.TransactOpts, _projectId)
}

// ClearProjectProposers is a paid mutator transaction binding the contract method 0xac2aedfd.
//
// Solidity: function clearProjectProposers(bytes32 _projectId) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) ClearProjectProposers(_projectId [32]byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.ClearProjectProposers(&_WalletPayments.TransactOpts, _projectId)
}

// Consolidate is a paid mutator transaction binding the contract method 0xcd41ec2c.
//
// Solidity: function consolidate((bytes32,string) _account, uint8 _mode, uint256 _maxFee, address _claimBackAddress) payable returns(uint64 _operationId)
func (_WalletPayments *WalletPaymentsTransactor) Consolidate(opts *bind.TransactOpts, _account WalletAccount, _mode uint8, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "consolidate", _account, _mode, _maxFee, _claimBackAddress)
}

// Consolidate is a paid mutator transaction binding the contract method 0xcd41ec2c.
//
// Solidity: function consolidate((bytes32,string) _account, uint8 _mode, uint256 _maxFee, address _claimBackAddress) payable returns(uint64 _operationId)
func (_WalletPayments *WalletPaymentsSession) Consolidate(_account WalletAccount, _mode uint8, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.Consolidate(&_WalletPayments.TransactOpts, _account, _mode, _maxFee, _claimBackAddress)
}

// Consolidate is a paid mutator transaction binding the contract method 0xcd41ec2c.
//
// Solidity: function consolidate((bytes32,string) _account, uint8 _mode, uint256 _maxFee, address _claimBackAddress) payable returns(uint64 _operationId)
func (_WalletPayments *WalletPaymentsTransactorSession) Consolidate(_account WalletAccount, _mode uint8, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.Consolidate(&_WalletPayments.TransactOpts, _account, _mode, _maxFee, _claimBackAddress)
}

// CreateEscrow is a paid mutator transaction binding the contract method 0x7e7b473c.
//
// Solidity: function createEscrow((bytes32,string) _account, (bytes32,uint256,uint64,bytes) _terms, uint256 _maxFee, address _claimBackAddress) payable returns(uint64 _operationId)
func (_WalletPayments *WalletPaymentsTransactor) CreateEscrow(opts *bind.TransactOpts, _account WalletAccount, _terms IEscrowsEscrowTerms, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "createEscrow", _account, _terms, _maxFee, _claimBackAddress)
}

// CreateEscrow is a paid mutator transaction binding the contract method 0x7e7b473c.
//
// Solidity: function createEscrow((bytes32,string) _account, (bytes32,uint256,uint64,bytes) _terms, uint256 _maxFee, address _claimBackAddress) payable returns(uint64 _operationId)
func (_WalletPayments *WalletPaymentsSession) CreateEscrow(_account WalletAccount, _terms IEscrowsEscrowTerms, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.CreateEscrow(&_WalletPayments.TransactOpts, _account, _terms, _maxFee, _claimBackAddress)
}

// CreateEscrow is a paid mutator transaction binding the contract method 0x7e7b473c.
//
// Solidity: function createEscrow((bytes32,string) _account, (bytes32,uint256,uint64,bytes) _terms, uint256 _maxFee, address _claimBackAddress) payable returns(uint64 _operationId)
func (_WalletPayments *WalletPaymentsTransactorSession) CreateEscrow(_account WalletAccount, _terms IEscrowsEscrowTerms, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.CreateEscrow(&_WalletPayments.TransactOpts, _account, _terms, _maxFee, _claimBackAddress)
}

// CreditFeePool is a paid mutator transaction binding the contract method 0xed99221b.
//
// Solidity: function creditFeePool((bytes32,string) _account, uint256 _amount) returns()
func (_WalletPayments *WalletPaymentsTransactor) CreditFeePool(opts *bind.TransactOpts, _account WalletAccount, _amount *big.Int) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "creditFeePool", _account, _amount)
}

// CreditFeePool is a paid mutator transaction binding the contract method 0xed99221b.
//
// Solidity: function creditFeePool((bytes32,string) _account, uint256 _amount) returns()
func (_WalletPayments *WalletPaymentsSession) CreditFeePool(_account WalletAccount, _amount *big.Int) (*types.Transaction, error) {
	return _WalletPayments.Contract.CreditFeePool(&_WalletPayments.TransactOpts, _account, _amount)
}

// CreditFeePool is a paid mutator transaction binding the contract method 0xed99221b.
//
// Solidity: function creditFeePool((bytes32,string) _account, uint256 _amount) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) CreditFeePool(_account WalletAccount, _amount *big.Int) (*types.Transaction, error) {
	return _WalletPayments.Contract.CreditFeePool(&_WalletPayments.TransactOpts, _account, _amount)
}

// DiamondCut is a paid mutator transaction binding the contract method 0x1f931c1c.
//
// Solidity: function diamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata) returns()
func (_WalletPayments *WalletPaymentsTransactor) DiamondCut(opts *bind.TransactOpts, _diamondCut []IDiamondFacetCut, _init common.Address, _calldata []byte) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "diamondCut", _diamondCut, _init, _calldata)
}

// DiamondCut is a paid mutator transaction binding the contract method 0x1f931c1c.
//
// Solidity: function diamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata) returns()
func (_WalletPayments *WalletPaymentsSession) DiamondCut(_diamondCut []IDiamondFacetCut, _init common.Address, _calldata []byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.DiamondCut(&_WalletPayments.TransactOpts, _diamondCut, _init, _calldata)
}

// DiamondCut is a paid mutator transaction binding the contract method 0x1f931c1c.
//
// Solidity: function diamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) DiamondCut(_diamondCut []IDiamondFacetCut, _init common.Address, _calldata []byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.DiamondCut(&_WalletPayments.TransactOpts, _diamondCut, _init, _calldata)
}

// ExecuteGovernanceCall is a paid mutator transaction binding the contract method 0x20c5f99d.
//
// Solidity: function executeGovernanceCall(bytes _encodedCall) payable returns()
func (_WalletPayments *WalletPaymentsTransactor) ExecuteGovernanceCall(opts *bind.TransactOpts, _encodedCall []byte) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "executeGovernanceCall", _encodedCall)
}

// ExecuteGovernanceCall is a paid mutator transaction binding the contract method 0x20c5f99d.
//
// Solidity: function executeGovernanceCall(bytes _encodedCall) payable returns()
func (_WalletPayments *WalletPaymentsSession) ExecuteGovernanceCall(_encodedCall []byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.ExecuteGovernanceCall(&_WalletPayments.TransactOpts, _encodedCall)
}

// ExecuteGovernanceCall is a paid mutator transaction binding the contract method 0x20c5f99d.
//
// Solidity: function executeGovernanceCall(bytes _encodedCall) payable returns()
func (_WalletPayments *WalletPaymentsTransactorSession) ExecuteGovernanceCall(_encodedCall []byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.ExecuteGovernanceCall(&_WalletPayments.TransactOpts, _encodedCall)
}

// FinalizeConfirmedAttempt is a paid mutator transaction binding the contract method 0x496d9db0.
//
// Solidity: function finalizeConfirmedAttempt(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(string,uint64,uint32,uint64,bytes32),(address,uint256,uint32,bytes32,bytes32,uint64,uint128)) _proof, (uint32,bytes32) _commitment) returns()
func (_WalletPayments *WalletPaymentsTransactor) FinalizeConfirmedAttempt(opts *bind.TransactOpts, _proof ICspProposalCheckProof, _commitment IBtcAccountsBtcConfirmedAttemptCommitment) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "finalizeConfirmedAttempt", _proof, _commitment)
}

// FinalizeConfirmedAttempt is a paid mutator transaction binding the contract method 0x496d9db0.
//
// Solidity: function finalizeConfirmedAttempt(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(string,uint64,uint32,uint64,bytes32),(address,uint256,uint32,bytes32,bytes32,uint64,uint128)) _proof, (uint32,bytes32) _commitment) returns()
func (_WalletPayments *WalletPaymentsSession) FinalizeConfirmedAttempt(_proof ICspProposalCheckProof, _commitment IBtcAccountsBtcConfirmedAttemptCommitment) (*types.Transaction, error) {
	return _WalletPayments.Contract.FinalizeConfirmedAttempt(&_WalletPayments.TransactOpts, _proof, _commitment)
}

// FinalizeConfirmedAttempt is a paid mutator transaction binding the contract method 0x496d9db0.
//
// Solidity: function finalizeConfirmedAttempt(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(string,uint64,uint32,uint64,bytes32),(address,uint256,uint32,bytes32,bytes32,uint64,uint128)) _proof, (uint32,bytes32) _commitment) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) FinalizeConfirmedAttempt(_proof ICspProposalCheckProof, _commitment IBtcAccountsBtcConfirmedAttemptCommitment) (*types.Transaction, error) {
	return _WalletPayments.Contract.FinalizeConfirmedAttempt(&_WalletPayments.TransactOpts, _proof, _commitment)
}

// FinalizeProposal is a paid mutator transaction binding the contract method 0x2959b7e2.
//
// Solidity: function finalizeProposal(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(string,uint64,uint32,uint64,bytes32),(address,uint256,uint32,bytes32,bytes32,uint64,uint128)) _proof, (uint32,uint64,uint32,bytes32,bytes32) _commitment, (bytes32,uint32,uint64,uint64) _blockReference) returns()
func (_WalletPayments *WalletPaymentsTransactor) FinalizeProposal(opts *bind.TransactOpts, _proof ICspProposalCheckProof, _commitment IBtcAccountsBtcProposalCommitment, _blockReference IBtcParamsBtcBlockReference) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "finalizeProposal", _proof, _commitment, _blockReference)
}

// FinalizeProposal is a paid mutator transaction binding the contract method 0x2959b7e2.
//
// Solidity: function finalizeProposal(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(string,uint64,uint32,uint64,bytes32),(address,uint256,uint32,bytes32,bytes32,uint64,uint128)) _proof, (uint32,uint64,uint32,bytes32,bytes32) _commitment, (bytes32,uint32,uint64,uint64) _blockReference) returns()
func (_WalletPayments *WalletPaymentsSession) FinalizeProposal(_proof ICspProposalCheckProof, _commitment IBtcAccountsBtcProposalCommitment, _blockReference IBtcParamsBtcBlockReference) (*types.Transaction, error) {
	return _WalletPayments.Contract.FinalizeProposal(&_WalletPayments.TransactOpts, _proof, _commitment, _blockReference)
}

// FinalizeProposal is a paid mutator transaction binding the contract method 0x2959b7e2.
//
// Solidity: function finalizeProposal(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(string,uint64,uint32,uint64,bytes32),(address,uint256,uint32,bytes32,bytes32,uint64,uint128)) _proof, (uint32,uint64,uint32,bytes32,bytes32) _commitment, (bytes32,uint32,uint64,uint64) _blockReference) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) FinalizeProposal(_proof ICspProposalCheckProof, _commitment IBtcAccountsBtcProposalCommitment, _blockReference IBtcParamsBtcBlockReference) (*types.Transaction, error) {
	return _WalletPayments.Contract.FinalizeProposal(&_WalletPayments.TransactOpts, _proof, _commitment, _blockReference)
}

// NullifyOperation is a paid mutator transaction binding the contract method 0x6a33d505.
//
// Solidity: function nullifyOperation((bytes32,string) _account, uint64 _operationId, uint256 _maxFee, address _claimBackAddress) payable returns(uint32 _attempt)
func (_WalletPayments *WalletPaymentsTransactor) NullifyOperation(opts *bind.TransactOpts, _account WalletAccount, _operationId uint64, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "nullifyOperation", _account, _operationId, _maxFee, _claimBackAddress)
}

// NullifyOperation is a paid mutator transaction binding the contract method 0x6a33d505.
//
// Solidity: function nullifyOperation((bytes32,string) _account, uint64 _operationId, uint256 _maxFee, address _claimBackAddress) payable returns(uint32 _attempt)
func (_WalletPayments *WalletPaymentsSession) NullifyOperation(_account WalletAccount, _operationId uint64, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.NullifyOperation(&_WalletPayments.TransactOpts, _account, _operationId, _maxFee, _claimBackAddress)
}

// NullifyOperation is a paid mutator transaction binding the contract method 0x6a33d505.
//
// Solidity: function nullifyOperation((bytes32,string) _account, uint64 _operationId, uint256 _maxFee, address _claimBackAddress) payable returns(uint32 _attempt)
func (_WalletPayments *WalletPaymentsTransactorSession) NullifyOperation(_account WalletAccount, _operationId uint64, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.NullifyOperation(&_WalletPayments.TransactOpts, _account, _operationId, _maxFee, _claimBackAddress)
}

// Pay is a paid mutator transaction binding the contract method 0xdc4004c2.
//
// Solidity: function pay((bytes32,string) _account, (string,bytes,uint256,bytes32) _paymentInstruction, uint256 _maxFee, address _claimBackAddress) payable returns(uint64 _paymentId)
func (_WalletPayments *WalletPaymentsTransactor) Pay(opts *bind.TransactOpts, _account WalletAccount, _paymentInstruction PaymentInstruction, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "pay", _account, _paymentInstruction, _maxFee, _claimBackAddress)
}

// Pay is a paid mutator transaction binding the contract method 0xdc4004c2.
//
// Solidity: function pay((bytes32,string) _account, (string,bytes,uint256,bytes32) _paymentInstruction, uint256 _maxFee, address _claimBackAddress) payable returns(uint64 _paymentId)
func (_WalletPayments *WalletPaymentsSession) Pay(_account WalletAccount, _paymentInstruction PaymentInstruction, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.Pay(&_WalletPayments.TransactOpts, _account, _paymentInstruction, _maxFee, _claimBackAddress)
}

// Pay is a paid mutator transaction binding the contract method 0xdc4004c2.
//
// Solidity: function pay((bytes32,string) _account, (string,bytes,uint256,bytes32) _paymentInstruction, uint256 _maxFee, address _claimBackAddress) payable returns(uint64 _paymentId)
func (_WalletPayments *WalletPaymentsTransactorSession) Pay(_account WalletAccount, _paymentInstruction PaymentInstruction, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.Pay(&_WalletPayments.TransactOpts, _account, _paymentInstruction, _maxFee, _claimBackAddress)
}

// RecordBtcBlockReference is a paid mutator transaction binding the contract method 0xfee33c60.
//
// Solidity: function recordBtcBlockReference(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(bytes32),(uint32,uint64,uint64)) _proof) returns(bool _recorded)
func (_WalletPayments *WalletPaymentsTransactor) RecordBtcBlockReference(opts *bind.TransactOpts, _proof IBtcBlockReferenceProof) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "recordBtcBlockReference", _proof)
}

// RecordBtcBlockReference is a paid mutator transaction binding the contract method 0xfee33c60.
//
// Solidity: function recordBtcBlockReference(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(bytes32),(uint32,uint64,uint64)) _proof) returns(bool _recorded)
func (_WalletPayments *WalletPaymentsSession) RecordBtcBlockReference(_proof IBtcBlockReferenceProof) (*types.Transaction, error) {
	return _WalletPayments.Contract.RecordBtcBlockReference(&_WalletPayments.TransactOpts, _proof)
}

// RecordBtcBlockReference is a paid mutator transaction binding the contract method 0xfee33c60.
//
// Solidity: function recordBtcBlockReference(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(bytes32),(uint32,uint64,uint64)) _proof) returns(bool _recorded)
func (_WalletPayments *WalletPaymentsTransactorSession) RecordBtcBlockReference(_proof IBtcBlockReferenceProof) (*types.Transaction, error) {
	return _WalletPayments.Contract.RecordBtcBlockReference(&_WalletPayments.TransactOpts, _proof)
}

// RefreshEligible is a paid mutator transaction binding the contract method 0xb3f7998f.
//
// Solidity: function refreshEligible((bytes32,string) _account) returns(bool _moved)
func (_WalletPayments *WalletPaymentsTransactor) RefreshEligible(opts *bind.TransactOpts, _account WalletAccount) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "refreshEligible", _account)
}

// RefreshEligible is a paid mutator transaction binding the contract method 0xb3f7998f.
//
// Solidity: function refreshEligible((bytes32,string) _account) returns(bool _moved)
func (_WalletPayments *WalletPaymentsSession) RefreshEligible(_account WalletAccount) (*types.Transaction, error) {
	return _WalletPayments.Contract.RefreshEligible(&_WalletPayments.TransactOpts, _account)
}

// RefreshEligible is a paid mutator transaction binding the contract method 0xb3f7998f.
//
// Solidity: function refreshEligible((bytes32,string) _account) returns(bool _moved)
func (_WalletPayments *WalletPaymentsTransactorSession) RefreshEligible(_account WalletAccount) (*types.Transaction, error) {
	return _WalletPayments.Contract.RefreshEligible(&_WalletPayments.TransactOpts, _account)
}

// RegisterSources is a paid mutator transaction binding the contract method 0xf8c90fb6.
//
// Solidity: function registerSources((bytes32,bytes32,bytes32,uint8,uint8)[] _registrations) returns()
func (_WalletPayments *WalletPaymentsTransactor) RegisterSources(opts *bind.TransactOpts, _registrations []ISourceConfigSourceRegistration) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "registerSources", _registrations)
}

// RegisterSources is a paid mutator transaction binding the contract method 0xf8c90fb6.
//
// Solidity: function registerSources((bytes32,bytes32,bytes32,uint8,uint8)[] _registrations) returns()
func (_WalletPayments *WalletPaymentsSession) RegisterSources(_registrations []ISourceConfigSourceRegistration) (*types.Transaction, error) {
	return _WalletPayments.Contract.RegisterSources(&_WalletPayments.TransactOpts, _registrations)
}

// RegisterSources is a paid mutator transaction binding the contract method 0xf8c90fb6.
//
// Solidity: function registerSources((bytes32,bytes32,bytes32,uint8,uint8)[] _registrations) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) RegisterSources(_registrations []ISourceConfigSourceRegistration) (*types.Transaction, error) {
	return _WalletPayments.Contract.RegisterSources(&_WalletPayments.TransactOpts, _registrations)
}

// Reissue is a paid mutator transaction binding the contract method 0xf7de1297.
//
// Solidity: function reissue((bytes32,string) _account, uint64 _paymentId, (string,bytes,uint256,bytes32)[] _retainedInstructions, uint64[] _nullifiedPaymentIds, (uint256,(int16,uint16)[]) _reissueFeeParams, address _claimBackAddress) payable returns(bool _finalized)
func (_WalletPayments *WalletPaymentsTransactor) Reissue(opts *bind.TransactOpts, _account WalletAccount, _paymentId uint64, _retainedInstructions []PaymentInstruction, _nullifiedPaymentIds []uint64, _reissueFeeParams ReissueFeeParams, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "reissue", _account, _paymentId, _retainedInstructions, _nullifiedPaymentIds, _reissueFeeParams, _claimBackAddress)
}

// Reissue is a paid mutator transaction binding the contract method 0xf7de1297.
//
// Solidity: function reissue((bytes32,string) _account, uint64 _paymentId, (string,bytes,uint256,bytes32)[] _retainedInstructions, uint64[] _nullifiedPaymentIds, (uint256,(int16,uint16)[]) _reissueFeeParams, address _claimBackAddress) payable returns(bool _finalized)
func (_WalletPayments *WalletPaymentsSession) Reissue(_account WalletAccount, _paymentId uint64, _retainedInstructions []PaymentInstruction, _nullifiedPaymentIds []uint64, _reissueFeeParams ReissueFeeParams, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.Reissue(&_WalletPayments.TransactOpts, _account, _paymentId, _retainedInstructions, _nullifiedPaymentIds, _reissueFeeParams, _claimBackAddress)
}

// Reissue is a paid mutator transaction binding the contract method 0xf7de1297.
//
// Solidity: function reissue((bytes32,string) _account, uint64 _paymentId, (string,bytes,uint256,bytes32)[] _retainedInstructions, uint64[] _nullifiedPaymentIds, (uint256,(int16,uint16)[]) _reissueFeeParams, address _claimBackAddress) payable returns(bool _finalized)
func (_WalletPayments *WalletPaymentsTransactorSession) Reissue(_account WalletAccount, _paymentId uint64, _retainedInstructions []PaymentInstruction, _nullifiedPaymentIds []uint64, _reissueFeeParams ReissueFeeParams, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.Reissue(&_WalletPayments.TransactOpts, _account, _paymentId, _retainedInstructions, _nullifiedPaymentIds, _reissueFeeParams, _claimBackAddress)
}

// ReissueOperation is a paid mutator transaction binding the contract method 0xf10cc52c.
//
// Solidity: function reissueOperation((bytes32,string) _account, uint64 _operationId, uint256 _maxFee, address _claimBackAddress) payable returns(uint32 _attempt)
func (_WalletPayments *WalletPaymentsTransactor) ReissueOperation(opts *bind.TransactOpts, _account WalletAccount, _operationId uint64, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "reissueOperation", _account, _operationId, _maxFee, _claimBackAddress)
}

// ReissueOperation is a paid mutator transaction binding the contract method 0xf10cc52c.
//
// Solidity: function reissueOperation((bytes32,string) _account, uint64 _operationId, uint256 _maxFee, address _claimBackAddress) payable returns(uint32 _attempt)
func (_WalletPayments *WalletPaymentsSession) ReissueOperation(_account WalletAccount, _operationId uint64, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.ReissueOperation(&_WalletPayments.TransactOpts, _account, _operationId, _maxFee, _claimBackAddress)
}

// ReissueOperation is a paid mutator transaction binding the contract method 0xf10cc52c.
//
// Solidity: function reissueOperation((bytes32,string) _account, uint64 _operationId, uint256 _maxFee, address _claimBackAddress) payable returns(uint32 _attempt)
func (_WalletPayments *WalletPaymentsTransactorSession) ReissueOperation(_account WalletAccount, _operationId uint64, _maxFee *big.Int, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.ReissueOperation(&_WalletPayments.TransactOpts, _account, _operationId, _maxFee, _claimBackAddress)
}

// RemoveDefaultProposers is a paid mutator transaction binding the contract method 0xf944893a.
//
// Solidity: function removeDefaultProposers(bytes32 _sourceId, address[] _proposers) returns()
func (_WalletPayments *WalletPaymentsTransactor) RemoveDefaultProposers(opts *bind.TransactOpts, _sourceId [32]byte, _proposers []common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "removeDefaultProposers", _sourceId, _proposers)
}

// RemoveDefaultProposers is a paid mutator transaction binding the contract method 0xf944893a.
//
// Solidity: function removeDefaultProposers(bytes32 _sourceId, address[] _proposers) returns()
func (_WalletPayments *WalletPaymentsSession) RemoveDefaultProposers(_sourceId [32]byte, _proposers []common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.RemoveDefaultProposers(&_WalletPayments.TransactOpts, _sourceId, _proposers)
}

// RemoveDefaultProposers is a paid mutator transaction binding the contract method 0xf944893a.
//
// Solidity: function removeDefaultProposers(bytes32 _sourceId, address[] _proposers) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) RemoveDefaultProposers(_sourceId [32]byte, _proposers []common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.RemoveDefaultProposers(&_WalletPayments.TransactOpts, _sourceId, _proposers)
}

// RequestBtcAccountConfiguredAttestation is a paid mutator transaction binding the contract method 0x58a3b1da.
//
// Solidity: function requestBtcAccountConfiguredAttestation(address _walletRegistry, bytes32 _walletId, bytes32 _sourceId, uint32 _accountIndex, (bytes32,uint32)[] _anchors, address[] _teeIds, address _proofOwner, address _claimBackAddress) payable returns()
func (_WalletPayments *WalletPaymentsTransactor) RequestBtcAccountConfiguredAttestation(opts *bind.TransactOpts, _walletRegistry common.Address, _walletId [32]byte, _sourceId [32]byte, _accountIndex uint32, _anchors []IBtcAccountConfiguredAnchor, _teeIds []common.Address, _proofOwner common.Address, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "requestBtcAccountConfiguredAttestation", _walletRegistry, _walletId, _sourceId, _accountIndex, _anchors, _teeIds, _proofOwner, _claimBackAddress)
}

// RequestBtcAccountConfiguredAttestation is a paid mutator transaction binding the contract method 0x58a3b1da.
//
// Solidity: function requestBtcAccountConfiguredAttestation(address _walletRegistry, bytes32 _walletId, bytes32 _sourceId, uint32 _accountIndex, (bytes32,uint32)[] _anchors, address[] _teeIds, address _proofOwner, address _claimBackAddress) payable returns()
func (_WalletPayments *WalletPaymentsSession) RequestBtcAccountConfiguredAttestation(_walletRegistry common.Address, _walletId [32]byte, _sourceId [32]byte, _accountIndex uint32, _anchors []IBtcAccountConfiguredAnchor, _teeIds []common.Address, _proofOwner common.Address, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.RequestBtcAccountConfiguredAttestation(&_WalletPayments.TransactOpts, _walletRegistry, _walletId, _sourceId, _accountIndex, _anchors, _teeIds, _proofOwner, _claimBackAddress)
}

// RequestBtcAccountConfiguredAttestation is a paid mutator transaction binding the contract method 0x58a3b1da.
//
// Solidity: function requestBtcAccountConfiguredAttestation(address _walletRegistry, bytes32 _walletId, bytes32 _sourceId, uint32 _accountIndex, (bytes32,uint32)[] _anchors, address[] _teeIds, address _proofOwner, address _claimBackAddress) payable returns()
func (_WalletPayments *WalletPaymentsTransactorSession) RequestBtcAccountConfiguredAttestation(_walletRegistry common.Address, _walletId [32]byte, _sourceId [32]byte, _accountIndex uint32, _anchors []IBtcAccountConfiguredAnchor, _teeIds []common.Address, _proofOwner common.Address, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.RequestBtcAccountConfiguredAttestation(&_WalletPayments.TransactOpts, _walletRegistry, _walletId, _sourceId, _accountIndex, _anchors, _teeIds, _proofOwner, _claimBackAddress)
}

// RequestNativeNonceAccountConfiguredAttestation is a paid mutator transaction binding the contract method 0xc262cf6b.
//
// Solidity: function requestNativeNonceAccountConfiguredAttestation(address _walletRegistry, bytes32 _walletId, bytes32 _sourceId, string _accountAddress, address[] _teeIds, address _proofOwner, address _claimBackAddress) payable returns()
func (_WalletPayments *WalletPaymentsTransactor) RequestNativeNonceAccountConfiguredAttestation(opts *bind.TransactOpts, _walletRegistry common.Address, _walletId [32]byte, _sourceId [32]byte, _accountAddress string, _teeIds []common.Address, _proofOwner common.Address, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "requestNativeNonceAccountConfiguredAttestation", _walletRegistry, _walletId, _sourceId, _accountAddress, _teeIds, _proofOwner, _claimBackAddress)
}

// RequestNativeNonceAccountConfiguredAttestation is a paid mutator transaction binding the contract method 0xc262cf6b.
//
// Solidity: function requestNativeNonceAccountConfiguredAttestation(address _walletRegistry, bytes32 _walletId, bytes32 _sourceId, string _accountAddress, address[] _teeIds, address _proofOwner, address _claimBackAddress) payable returns()
func (_WalletPayments *WalletPaymentsSession) RequestNativeNonceAccountConfiguredAttestation(_walletRegistry common.Address, _walletId [32]byte, _sourceId [32]byte, _accountAddress string, _teeIds []common.Address, _proofOwner common.Address, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.RequestNativeNonceAccountConfiguredAttestation(&_WalletPayments.TransactOpts, _walletRegistry, _walletId, _sourceId, _accountAddress, _teeIds, _proofOwner, _claimBackAddress)
}

// RequestNativeNonceAccountConfiguredAttestation is a paid mutator transaction binding the contract method 0xc262cf6b.
//
// Solidity: function requestNativeNonceAccountConfiguredAttestation(address _walletRegistry, bytes32 _walletId, bytes32 _sourceId, string _accountAddress, address[] _teeIds, address _proofOwner, address _claimBackAddress) payable returns()
func (_WalletPayments *WalletPaymentsTransactorSession) RequestNativeNonceAccountConfiguredAttestation(_walletRegistry common.Address, _walletId [32]byte, _sourceId [32]byte, _accountAddress string, _teeIds []common.Address, _proofOwner common.Address, _claimBackAddress common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.RequestNativeNonceAccountConfiguredAttestation(&_WalletPayments.TransactOpts, _walletRegistry, _walletId, _sourceId, _accountAddress, _teeIds, _proofOwner, _claimBackAddress)
}

// RequestNativeNonceSigning is a paid mutator transaction binding the contract method 0x3139952f.
//
// Solidity: function requestNativeNonceSigning((bytes32,string) _account, uint64 _paymentId, (string,bytes,uint256,bytes32) _paymentInstruction, uint256 _maxFee, bytes _feeSchedule) payable returns()
func (_WalletPayments *WalletPaymentsTransactor) RequestNativeNonceSigning(opts *bind.TransactOpts, _account WalletAccount, _paymentId uint64, _paymentInstruction PaymentInstruction, _maxFee *big.Int, _feeSchedule []byte) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "requestNativeNonceSigning", _account, _paymentId, _paymentInstruction, _maxFee, _feeSchedule)
}

// RequestNativeNonceSigning is a paid mutator transaction binding the contract method 0x3139952f.
//
// Solidity: function requestNativeNonceSigning((bytes32,string) _account, uint64 _paymentId, (string,bytes,uint256,bytes32) _paymentInstruction, uint256 _maxFee, bytes _feeSchedule) payable returns()
func (_WalletPayments *WalletPaymentsSession) RequestNativeNonceSigning(_account WalletAccount, _paymentId uint64, _paymentInstruction PaymentInstruction, _maxFee *big.Int, _feeSchedule []byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.RequestNativeNonceSigning(&_WalletPayments.TransactOpts, _account, _paymentId, _paymentInstruction, _maxFee, _feeSchedule)
}

// RequestNativeNonceSigning is a paid mutator transaction binding the contract method 0x3139952f.
//
// Solidity: function requestNativeNonceSigning((bytes32,string) _account, uint64 _paymentId, (string,bytes,uint256,bytes32) _paymentInstruction, uint256 _maxFee, bytes _feeSchedule) payable returns()
func (_WalletPayments *WalletPaymentsTransactorSession) RequestNativeNonceSigning(_account WalletAccount, _paymentId uint64, _paymentInstruction PaymentInstruction, _maxFee *big.Int, _feeSchedule []byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.RequestNativeNonceSigning(&_WalletPayments.TransactOpts, _account, _paymentId, _paymentInstruction, _maxFee, _feeSchedule)
}

// RequestSigning is a paid mutator transaction binding the contract method 0xc26145d2.
//
// Solidity: function requestSigning((bytes32,string) _account, uint64 _sequencePosition) payable returns()
func (_WalletPayments *WalletPaymentsTransactor) RequestSigning(opts *bind.TransactOpts, _account WalletAccount, _sequencePosition uint64) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "requestSigning", _account, _sequencePosition)
}

// RequestSigning is a paid mutator transaction binding the contract method 0xc26145d2.
//
// Solidity: function requestSigning((bytes32,string) _account, uint64 _sequencePosition) payable returns()
func (_WalletPayments *WalletPaymentsSession) RequestSigning(_account WalletAccount, _sequencePosition uint64) (*types.Transaction, error) {
	return _WalletPayments.Contract.RequestSigning(&_WalletPayments.TransactOpts, _account, _sequencePosition)
}

// RequestSigning is a paid mutator transaction binding the contract method 0xc26145d2.
//
// Solidity: function requestSigning((bytes32,string) _account, uint64 _sequencePosition) payable returns()
func (_WalletPayments *WalletPaymentsTransactorSession) RequestSigning(_account WalletAccount, _sequencePosition uint64) (*types.Transaction, error) {
	return _WalletPayments.Contract.RequestSigning(&_WalletPayments.TransactOpts, _account, _sequencePosition)
}

// SetAccountBtcWalletParams is a paid mutator transaction binding the contract method 0xa6235d19.
//
// Solidity: function setAccountBtcWalletParams((bytes32,string) _account, (uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) _params) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetAccountBtcWalletParams(opts *bind.TransactOpts, _account WalletAccount, _params IBtcParamsBtcWalletParams) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setAccountBtcWalletParams", _account, _params)
}

// SetAccountBtcWalletParams is a paid mutator transaction binding the contract method 0xa6235d19.
//
// Solidity: function setAccountBtcWalletParams((bytes32,string) _account, (uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) _params) returns()
func (_WalletPayments *WalletPaymentsSession) SetAccountBtcWalletParams(_account WalletAccount, _params IBtcParamsBtcWalletParams) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetAccountBtcWalletParams(&_WalletPayments.TransactOpts, _account, _params)
}

// SetAccountBtcWalletParams is a paid mutator transaction binding the contract method 0xa6235d19.
//
// Solidity: function setAccountBtcWalletParams((bytes32,string) _account, (uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) _params) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetAccountBtcWalletParams(_account WalletAccount, _params IBtcParamsBtcWalletParams) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetAccountBtcWalletParams(&_WalletPayments.TransactOpts, _account, _params)
}

// SetAccountFeeSchedule is a paid mutator transaction binding the contract method 0x32ab4577.
//
// Solidity: function setAccountFeeSchedule((bytes32,string) _account, (int16,uint16)[] _feeSchedule) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetAccountFeeSchedule(opts *bind.TransactOpts, _account WalletAccount, _feeSchedule []FeeScheduleEntry) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setAccountFeeSchedule", _account, _feeSchedule)
}

// SetAccountFeeSchedule is a paid mutator transaction binding the contract method 0x32ab4577.
//
// Solidity: function setAccountFeeSchedule((bytes32,string) _account, (int16,uint16)[] _feeSchedule) returns()
func (_WalletPayments *WalletPaymentsSession) SetAccountFeeSchedule(_account WalletAccount, _feeSchedule []FeeScheduleEntry) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetAccountFeeSchedule(&_WalletPayments.TransactOpts, _account, _feeSchedule)
}

// SetAccountFeeSchedule is a paid mutator transaction binding the contract method 0x32ab4577.
//
// Solidity: function setAccountFeeSchedule((bytes32,string) _account, (int16,uint16)[] _feeSchedule) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetAccountFeeSchedule(_account WalletAccount, _feeSchedule []FeeScheduleEntry) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetAccountFeeSchedule(&_WalletPayments.TransactOpts, _account, _feeSchedule)
}

// SetAccountProposers is a paid mutator transaction binding the contract method 0x23f3826f.
//
// Solidity: function setAccountProposers((bytes32,string) _account, address[] _proposers) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetAccountProposers(opts *bind.TransactOpts, _account WalletAccount, _proposers []common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setAccountProposers", _account, _proposers)
}

// SetAccountProposers is a paid mutator transaction binding the contract method 0x23f3826f.
//
// Solidity: function setAccountProposers((bytes32,string) _account, address[] _proposers) returns()
func (_WalletPayments *WalletPaymentsSession) SetAccountProposers(_account WalletAccount, _proposers []common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetAccountProposers(&_WalletPayments.TransactOpts, _account, _proposers)
}

// SetAccountProposers is a paid mutator transaction binding the contract method 0x23f3826f.
//
// Solidity: function setAccountProposers((bytes32,string) _account, address[] _proposers) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetAccountProposers(_account WalletAccount, _proposers []common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetAccountProposers(&_WalletPayments.TransactOpts, _account, _proposers)
}

// SetBtcConsensusParams is a paid mutator transaction binding the contract method 0x509a8159.
//
// Solidity: function setBtcConsensusParams(bytes32 _sourceId, (uint8,uint32,uint16,uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint32,uint16,uint8,uint16,uint16,uint32) _params) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetBtcConsensusParams(opts *bind.TransactOpts, _sourceId [32]byte, _params IBtcParamsBtcConsensusParams) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setBtcConsensusParams", _sourceId, _params)
}

// SetBtcConsensusParams is a paid mutator transaction binding the contract method 0x509a8159.
//
// Solidity: function setBtcConsensusParams(bytes32 _sourceId, (uint8,uint32,uint16,uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint32,uint16,uint8,uint16,uint16,uint32) _params) returns()
func (_WalletPayments *WalletPaymentsSession) SetBtcConsensusParams(_sourceId [32]byte, _params IBtcParamsBtcConsensusParams) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetBtcConsensusParams(&_WalletPayments.TransactOpts, _sourceId, _params)
}

// SetBtcConsensusParams is a paid mutator transaction binding the contract method 0x509a8159.
//
// Solidity: function setBtcConsensusParams(bytes32 _sourceId, (uint8,uint32,uint16,uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint32,uint16,uint8,uint16,uint16,uint32) _params) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetBtcConsensusParams(_sourceId [32]byte, _params IBtcParamsBtcConsensusParams) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetBtcConsensusParams(&_WalletPayments.TransactOpts, _sourceId, _params)
}

// SetCspSourceSettings is a paid mutator transaction binding the contract method 0x067dc6f1.
//
// Solidity: function setCspSourceSettings(bytes32 _sourceId, (uint16,uint8,uint128) _settings) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetCspSourceSettings(opts *bind.TransactOpts, _sourceId [32]byte, _settings ICspProposalsCspSourceSettings) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setCspSourceSettings", _sourceId, _settings)
}

// SetCspSourceSettings is a paid mutator transaction binding the contract method 0x067dc6f1.
//
// Solidity: function setCspSourceSettings(bytes32 _sourceId, (uint16,uint8,uint128) _settings) returns()
func (_WalletPayments *WalletPaymentsSession) SetCspSourceSettings(_sourceId [32]byte, _settings ICspProposalsCspSourceSettings) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetCspSourceSettings(&_WalletPayments.TransactOpts, _sourceId, _settings)
}

// SetCspSourceSettings is a paid mutator transaction binding the contract method 0x067dc6f1.
//
// Solidity: function setCspSourceSettings(bytes32 _sourceId, (uint16,uint8,uint128) _settings) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetCspSourceSettings(_sourceId [32]byte, _settings ICspProposalsCspSourceSettings) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetCspSourceSettings(&_WalletPayments.TransactOpts, _sourceId, _settings)
}

// SetEscrowProfile is a paid mutator transaction binding the contract method 0xde240897.
//
// Solidity: function setEscrowProfile((bytes32,string) _account, bytes _counterparty) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetEscrowProfile(opts *bind.TransactOpts, _account WalletAccount, _counterparty []byte) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setEscrowProfile", _account, _counterparty)
}

// SetEscrowProfile is a paid mutator transaction binding the contract method 0xde240897.
//
// Solidity: function setEscrowProfile((bytes32,string) _account, bytes _counterparty) returns()
func (_WalletPayments *WalletPaymentsSession) SetEscrowProfile(_account WalletAccount, _counterparty []byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetEscrowProfile(&_WalletPayments.TransactOpts, _account, _counterparty)
}

// SetEscrowProfile is a paid mutator transaction binding the contract method 0xde240897.
//
// Solidity: function setEscrowProfile((bytes32,string) _account, bytes _counterparty) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetEscrowProfile(_account WalletAccount, _counterparty []byte) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetEscrowProfile(&_WalletPayments.TransactOpts, _account, _counterparty)
}

// SetFdc2ProofPolicy is a paid mutator transaction binding the contract method 0xd7b3c3cd.
//
// Solidity: function setFdc2ProofPolicy((uint16,uint16) _policy) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetFdc2ProofPolicy(opts *bind.TransactOpts, _policy IFdc2ProofPolicyProofPolicy) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setFdc2ProofPolicy", _policy)
}

// SetFdc2ProofPolicy is a paid mutator transaction binding the contract method 0xd7b3c3cd.
//
// Solidity: function setFdc2ProofPolicy((uint16,uint16) _policy) returns()
func (_WalletPayments *WalletPaymentsSession) SetFdc2ProofPolicy(_policy IFdc2ProofPolicyProofPolicy) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetFdc2ProofPolicy(&_WalletPayments.TransactOpts, _policy)
}

// SetFdc2ProofPolicy is a paid mutator transaction binding the contract method 0xd7b3c3cd.
//
// Solidity: function setFdc2ProofPolicy((uint16,uint16) _policy) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetFdc2ProofPolicy(_policy IFdc2ProofPolicyProofPolicy) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetFdc2ProofPolicy(&_WalletPayments.TransactOpts, _policy)
}

// SetFeeScheduleLimits is a paid mutator transaction binding the contract method 0x7d936e9d.
//
// Solidity: function setFeeScheduleLimits((uint16,uint8,bytes32)[] _limits) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetFeeScheduleLimits(opts *bind.TransactOpts, _limits []IFeeSchedulesFeeScheduleLimitsInput) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setFeeScheduleLimits", _limits)
}

// SetFeeScheduleLimits is a paid mutator transaction binding the contract method 0x7d936e9d.
//
// Solidity: function setFeeScheduleLimits((uint16,uint8,bytes32)[] _limits) returns()
func (_WalletPayments *WalletPaymentsSession) SetFeeScheduleLimits(_limits []IFeeSchedulesFeeScheduleLimitsInput) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetFeeScheduleLimits(&_WalletPayments.TransactOpts, _limits)
}

// SetFeeScheduleLimits is a paid mutator transaction binding the contract method 0x7d936e9d.
//
// Solidity: function setFeeScheduleLimits((uint16,uint8,bytes32)[] _limits) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetFeeScheduleLimits(_limits []IFeeSchedulesFeeScheduleLimitsInput) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetFeeScheduleLimits(&_WalletPayments.TransactOpts, _limits)
}

// SetProjectBtcWalletParams is a paid mutator transaction binding the contract method 0x57cdf86a.
//
// Solidity: function setProjectBtcWalletParams(bytes32 _projectId, (uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) _params) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetProjectBtcWalletParams(opts *bind.TransactOpts, _projectId [32]byte, _params IBtcParamsBtcWalletParams) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setProjectBtcWalletParams", _projectId, _params)
}

// SetProjectBtcWalletParams is a paid mutator transaction binding the contract method 0x57cdf86a.
//
// Solidity: function setProjectBtcWalletParams(bytes32 _projectId, (uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) _params) returns()
func (_WalletPayments *WalletPaymentsSession) SetProjectBtcWalletParams(_projectId [32]byte, _params IBtcParamsBtcWalletParams) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetProjectBtcWalletParams(&_WalletPayments.TransactOpts, _projectId, _params)
}

// SetProjectBtcWalletParams is a paid mutator transaction binding the contract method 0x57cdf86a.
//
// Solidity: function setProjectBtcWalletParams(bytes32 _projectId, (uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) _params) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetProjectBtcWalletParams(_projectId [32]byte, _params IBtcParamsBtcWalletParams) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetProjectBtcWalletParams(&_WalletPayments.TransactOpts, _projectId, _params)
}

// SetProjectFeeSchedule is a paid mutator transaction binding the contract method 0xe27d19bd.
//
// Solidity: function setProjectFeeSchedule(bytes32 _projectId, bytes32 _sourceId, (int16,uint16)[] _feeSchedule) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetProjectFeeSchedule(opts *bind.TransactOpts, _projectId [32]byte, _sourceId [32]byte, _feeSchedule []FeeScheduleEntry) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setProjectFeeSchedule", _projectId, _sourceId, _feeSchedule)
}

// SetProjectFeeSchedule is a paid mutator transaction binding the contract method 0xe27d19bd.
//
// Solidity: function setProjectFeeSchedule(bytes32 _projectId, bytes32 _sourceId, (int16,uint16)[] _feeSchedule) returns()
func (_WalletPayments *WalletPaymentsSession) SetProjectFeeSchedule(_projectId [32]byte, _sourceId [32]byte, _feeSchedule []FeeScheduleEntry) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetProjectFeeSchedule(&_WalletPayments.TransactOpts, _projectId, _sourceId, _feeSchedule)
}

// SetProjectFeeSchedule is a paid mutator transaction binding the contract method 0xe27d19bd.
//
// Solidity: function setProjectFeeSchedule(bytes32 _projectId, bytes32 _sourceId, (int16,uint16)[] _feeSchedule) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetProjectFeeSchedule(_projectId [32]byte, _sourceId [32]byte, _feeSchedule []FeeScheduleEntry) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetProjectFeeSchedule(&_WalletPayments.TransactOpts, _projectId, _sourceId, _feeSchedule)
}

// SetProjectProposers is a paid mutator transaction binding the contract method 0xe902206d.
//
// Solidity: function setProjectProposers(bytes32 _projectId, address[] _proposers) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetProjectProposers(opts *bind.TransactOpts, _projectId [32]byte, _proposers []common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setProjectProposers", _projectId, _proposers)
}

// SetProjectProposers is a paid mutator transaction binding the contract method 0xe902206d.
//
// Solidity: function setProjectProposers(bytes32 _projectId, address[] _proposers) returns()
func (_WalletPayments *WalletPaymentsSession) SetProjectProposers(_projectId [32]byte, _proposers []common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetProjectProposers(&_WalletPayments.TransactOpts, _projectId, _proposers)
}

// SetProjectProposers is a paid mutator transaction binding the contract method 0xe902206d.
//
// Solidity: function setProjectProposers(bytes32 _projectId, address[] _proposers) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetProjectProposers(_projectId [32]byte, _proposers []common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetProjectProposers(&_WalletPayments.TransactOpts, _projectId, _proposers)
}

// SetProposerUrl is a paid mutator transaction binding the contract method 0xa1808899.
//
// Solidity: function setProposerUrl(string _url) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetProposerUrl(opts *bind.TransactOpts, _url string) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setProposerUrl", _url)
}

// SetProposerUrl is a paid mutator transaction binding the contract method 0xa1808899.
//
// Solidity: function setProposerUrl(string _url) returns()
func (_WalletPayments *WalletPaymentsSession) SetProposerUrl(_url string) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetProposerUrl(&_WalletPayments.TransactOpts, _url)
}

// SetProposerUrl is a paid mutator transaction binding the contract method 0xa1808899.
//
// Solidity: function setProposerUrl(string _url) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetProposerUrl(_url string) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetProposerUrl(&_WalletPayments.TransactOpts, _url)
}

// SetSourceEscrowsEnabled is a paid mutator transaction binding the contract method 0xdb6411e9.
//
// Solidity: function setSourceEscrowsEnabled(bytes32 _sourceId, bool _custodianWallets, bool _teeWallets) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetSourceEscrowsEnabled(opts *bind.TransactOpts, _sourceId [32]byte, _custodianWallets bool, _teeWallets bool) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setSourceEscrowsEnabled", _sourceId, _custodianWallets, _teeWallets)
}

// SetSourceEscrowsEnabled is a paid mutator transaction binding the contract method 0xdb6411e9.
//
// Solidity: function setSourceEscrowsEnabled(bytes32 _sourceId, bool _custodianWallets, bool _teeWallets) returns()
func (_WalletPayments *WalletPaymentsSession) SetSourceEscrowsEnabled(_sourceId [32]byte, _custodianWallets bool, _teeWallets bool) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetSourceEscrowsEnabled(&_WalletPayments.TransactOpts, _sourceId, _custodianWallets, _teeWallets)
}

// SetSourceEscrowsEnabled is a paid mutator transaction binding the contract method 0xdb6411e9.
//
// Solidity: function setSourceEscrowsEnabled(bytes32 _sourceId, bool _custodianWallets, bool _teeWallets) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetSourceEscrowsEnabled(_sourceId [32]byte, _custodianWallets bool, _teeWallets bool) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetSourceEscrowsEnabled(&_WalletPayments.TransactOpts, _sourceId, _custodianWallets, _teeWallets)
}

// SetSourcesEnabled is a paid mutator transaction binding the contract method 0x62825a23.
//
// Solidity: function setSourcesEnabled(bytes32[] _sourceIds, bool _enabled) returns()
func (_WalletPayments *WalletPaymentsTransactor) SetSourcesEnabled(opts *bind.TransactOpts, _sourceIds [][32]byte, _enabled bool) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "setSourcesEnabled", _sourceIds, _enabled)
}

// SetSourcesEnabled is a paid mutator transaction binding the contract method 0x62825a23.
//
// Solidity: function setSourcesEnabled(bytes32[] _sourceIds, bool _enabled) returns()
func (_WalletPayments *WalletPaymentsSession) SetSourcesEnabled(_sourceIds [][32]byte, _enabled bool) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetSourcesEnabled(&_WalletPayments.TransactOpts, _sourceIds, _enabled)
}

// SetSourcesEnabled is a paid mutator transaction binding the contract method 0x62825a23.
//
// Solidity: function setSourcesEnabled(bytes32[] _sourceIds, bool _enabled) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SetSourcesEnabled(_sourceIds [][32]byte, _enabled bool) (*types.Transaction, error) {
	return _WalletPayments.Contract.SetSourcesEnabled(&_WalletPayments.TransactOpts, _sourceIds, _enabled)
}

// Settle is a paid mutator transaction binding the contract method 0xf5eb3083.
//
// Solidity: function settle((bytes32,string) _account, uint64 _sequencePosition) payable returns()
func (_WalletPayments *WalletPaymentsTransactor) Settle(opts *bind.TransactOpts, _account WalletAccount, _sequencePosition uint64) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "settle", _account, _sequencePosition)
}

// Settle is a paid mutator transaction binding the contract method 0xf5eb3083.
//
// Solidity: function settle((bytes32,string) _account, uint64 _sequencePosition) payable returns()
func (_WalletPayments *WalletPaymentsSession) Settle(_account WalletAccount, _sequencePosition uint64) (*types.Transaction, error) {
	return _WalletPayments.Contract.Settle(&_WalletPayments.TransactOpts, _account, _sequencePosition)
}

// Settle is a paid mutator transaction binding the contract method 0xf5eb3083.
//
// Solidity: function settle((bytes32,string) _account, uint64 _sequencePosition) payable returns()
func (_WalletPayments *WalletPaymentsTransactorSession) Settle(_account WalletAccount, _sequencePosition uint64) (*types.Transaction, error) {
	return _WalletPayments.Contract.Settle(&_WalletPayments.TransactOpts, _account, _sequencePosition)
}

// SwitchToProductionMode is a paid mutator transaction binding the contract method 0xf5a98383.
//
// Solidity: function switchToProductionMode() returns()
func (_WalletPayments *WalletPaymentsTransactor) SwitchToProductionMode(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "switchToProductionMode")
}

// SwitchToProductionMode is a paid mutator transaction binding the contract method 0xf5a98383.
//
// Solidity: function switchToProductionMode() returns()
func (_WalletPayments *WalletPaymentsSession) SwitchToProductionMode() (*types.Transaction, error) {
	return _WalletPayments.Contract.SwitchToProductionMode(&_WalletPayments.TransactOpts)
}

// SwitchToProductionMode is a paid mutator transaction binding the contract method 0xf5a98383.
//
// Solidity: function switchToProductionMode() returns()
func (_WalletPayments *WalletPaymentsTransactorSession) SwitchToProductionMode() (*types.Transaction, error) {
	return _WalletPayments.Contract.SwitchToProductionMode(&_WalletPayments.TransactOpts)
}

// UpdateContractAddresses is a paid mutator transaction binding the contract method 0xb00c0b76.
//
// Solidity: function updateContractAddresses(bytes32[] _contractNameHashes, address[] _contractAddresses) returns()
func (_WalletPayments *WalletPaymentsTransactor) UpdateContractAddresses(opts *bind.TransactOpts, _contractNameHashes [][32]byte, _contractAddresses []common.Address) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "updateContractAddresses", _contractNameHashes, _contractAddresses)
}

// UpdateContractAddresses is a paid mutator transaction binding the contract method 0xb00c0b76.
//
// Solidity: function updateContractAddresses(bytes32[] _contractNameHashes, address[] _contractAddresses) returns()
func (_WalletPayments *WalletPaymentsSession) UpdateContractAddresses(_contractNameHashes [][32]byte, _contractAddresses []common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.UpdateContractAddresses(&_WalletPayments.TransactOpts, _contractNameHashes, _contractAddresses)
}

// UpdateContractAddresses is a paid mutator transaction binding the contract method 0xb00c0b76.
//
// Solidity: function updateContractAddresses(bytes32[] _contractNameHashes, address[] _contractAddresses) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) UpdateContractAddresses(_contractNameHashes [][32]byte, _contractAddresses []common.Address) (*types.Transaction, error) {
	return _WalletPayments.Contract.UpdateContractAddresses(&_WalletPayments.TransactOpts, _contractNameHashes, _contractAddresses)
}

// VerifyWalletSettlement is a paid mutator transaction binding the contract method 0x528e6542.
//
// Solidity: function verifyWalletSettlement(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(bytes32,string,uint64,uint64),(uint256,uint256,(uint64,uint32)[])) _proof) returns(bool _valid)
func (_WalletPayments *WalletPaymentsTransactor) VerifyWalletSettlement(opts *bind.TransactOpts, _proof IWalletSettlementProof) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "verifyWalletSettlement", _proof)
}

// VerifyWalletSettlement is a paid mutator transaction binding the contract method 0x528e6542.
//
// Solidity: function verifyWalletSettlement(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(bytes32,string,uint64,uint64),(uint256,uint256,(uint64,uint32)[])) _proof) returns(bool _valid)
func (_WalletPayments *WalletPaymentsSession) VerifyWalletSettlement(_proof IWalletSettlementProof) (*types.Transaction, error) {
	return _WalletPayments.Contract.VerifyWalletSettlement(&_WalletPayments.TransactOpts, _proof)
}

// VerifyWalletSettlement is a paid mutator transaction binding the contract method 0x528e6542.
//
// Solidity: function verifyWalletSettlement(((bytes,(uint8,bytes32,bytes32)[],(uint8,bytes32,bytes32)[]),(bytes32,bytes32,uint16,address,address[],uint64,uint64),(bytes32,string,uint64,uint64),(uint256,uint256,(uint64,uint32)[])) _proof) returns(bool _valid)
func (_WalletPayments *WalletPaymentsTransactorSession) VerifyWalletSettlement(_proof IWalletSettlementProof) (*types.Transaction, error) {
	return _WalletPayments.Contract.VerifyWalletSettlement(&_WalletPayments.TransactOpts, _proof)
}

// WithdrawFeePool is a paid mutator transaction binding the contract method 0xee77f502.
//
// Solidity: function withdrawFeePool((bytes32,string) _account, uint256 _amount) returns()
func (_WalletPayments *WalletPaymentsTransactor) WithdrawFeePool(opts *bind.TransactOpts, _account WalletAccount, _amount *big.Int) (*types.Transaction, error) {
	return _WalletPayments.contract.Transact(opts, "withdrawFeePool", _account, _amount)
}

// WithdrawFeePool is a paid mutator transaction binding the contract method 0xee77f502.
//
// Solidity: function withdrawFeePool((bytes32,string) _account, uint256 _amount) returns()
func (_WalletPayments *WalletPaymentsSession) WithdrawFeePool(_account WalletAccount, _amount *big.Int) (*types.Transaction, error) {
	return _WalletPayments.Contract.WithdrawFeePool(&_WalletPayments.TransactOpts, _account, _amount)
}

// WithdrawFeePool is a paid mutator transaction binding the contract method 0xee77f502.
//
// Solidity: function withdrawFeePool((bytes32,string) _account, uint256 _amount) returns()
func (_WalletPayments *WalletPaymentsTransactorSession) WithdrawFeePool(_account WalletAccount, _amount *big.Int) (*types.Transaction, error) {
	return _WalletPayments.Contract.WithdrawFeePool(&_WalletPayments.TransactOpts, _account, _amount)
}

// WalletPaymentsAccountBtcWalletParamsSetIterator is returned from FilterAccountBtcWalletParamsSet and is used to iterate over the raw logs and unpacked data for AccountBtcWalletParamsSet events raised by the WalletPayments contract.
type WalletPaymentsAccountBtcWalletParamsSetIterator struct {
	Event *WalletPaymentsAccountBtcWalletParamsSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsAccountBtcWalletParamsSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsAccountBtcWalletParamsSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsAccountBtcWalletParamsSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsAccountBtcWalletParamsSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsAccountBtcWalletParamsSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsAccountBtcWalletParamsSet represents a AccountBtcWalletParamsSet event raised by the WalletPayments contract.
type WalletPaymentsAccountBtcWalletParamsSet struct {
	WalletId    [32]byte
	AccountHash [32]byte
	Params      IBtcParamsBtcWalletParams
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAccountBtcWalletParamsSet is a free log retrieval operation binding the contract event 0x8d031cf0d56db545689dabff236514051bd7679193c42cac17c7cf530018567a.
//
// Solidity: event AccountBtcWalletParamsSet(bytes32 indexed walletId, bytes32 indexed accountHash, (uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) params)
func (_WalletPayments *WalletPaymentsFilterer) FilterAccountBtcWalletParamsSet(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte) (*WalletPaymentsAccountBtcWalletParamsSetIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "AccountBtcWalletParamsSet", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsAccountBtcWalletParamsSetIterator{contract: _WalletPayments.contract, event: "AccountBtcWalletParamsSet", logs: logs, sub: sub}, nil
}

// WatchAccountBtcWalletParamsSet is a free log subscription operation binding the contract event 0x8d031cf0d56db545689dabff236514051bd7679193c42cac17c7cf530018567a.
//
// Solidity: event AccountBtcWalletParamsSet(bytes32 indexed walletId, bytes32 indexed accountHash, (uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) params)
func (_WalletPayments *WalletPaymentsFilterer) WatchAccountBtcWalletParamsSet(opts *bind.WatchOpts, sink chan<- *WalletPaymentsAccountBtcWalletParamsSet, walletId [][32]byte, accountHash [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "AccountBtcWalletParamsSet", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsAccountBtcWalletParamsSet)
				if err := _WalletPayments.contract.UnpackLog(event, "AccountBtcWalletParamsSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAccountBtcWalletParamsSet is a log parse operation binding the contract event 0x8d031cf0d56db545689dabff236514051bd7679193c42cac17c7cf530018567a.
//
// Solidity: event AccountBtcWalletParamsSet(bytes32 indexed walletId, bytes32 indexed accountHash, (uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) params)
func (_WalletPayments *WalletPaymentsFilterer) ParseAccountBtcWalletParamsSet(log types.Log) (*WalletPaymentsAccountBtcWalletParamsSet, error) {
	event := new(WalletPaymentsAccountBtcWalletParamsSet)
	if err := _WalletPayments.contract.UnpackLog(event, "AccountBtcWalletParamsSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsAccountFeeScheduleClearedIterator is returned from FilterAccountFeeScheduleCleared and is used to iterate over the raw logs and unpacked data for AccountFeeScheduleCleared events raised by the WalletPayments contract.
type WalletPaymentsAccountFeeScheduleClearedIterator struct {
	Event *WalletPaymentsAccountFeeScheduleCleared // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsAccountFeeScheduleClearedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsAccountFeeScheduleCleared)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsAccountFeeScheduleCleared)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsAccountFeeScheduleClearedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsAccountFeeScheduleClearedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsAccountFeeScheduleCleared represents a AccountFeeScheduleCleared event raised by the WalletPayments contract.
type WalletPaymentsAccountFeeScheduleCleared struct {
	WalletId    [32]byte
	AccountHash [32]byte
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAccountFeeScheduleCleared is a free log retrieval operation binding the contract event 0x18d9a4070c6c57ccbfe4292f39e0c4fc4bed1d8d0883929da2859c0c512a145f.
//
// Solidity: event AccountFeeScheduleCleared(bytes32 indexed walletId, bytes32 indexed accountHash)
func (_WalletPayments *WalletPaymentsFilterer) FilterAccountFeeScheduleCleared(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte) (*WalletPaymentsAccountFeeScheduleClearedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "AccountFeeScheduleCleared", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsAccountFeeScheduleClearedIterator{contract: _WalletPayments.contract, event: "AccountFeeScheduleCleared", logs: logs, sub: sub}, nil
}

// WatchAccountFeeScheduleCleared is a free log subscription operation binding the contract event 0x18d9a4070c6c57ccbfe4292f39e0c4fc4bed1d8d0883929da2859c0c512a145f.
//
// Solidity: event AccountFeeScheduleCleared(bytes32 indexed walletId, bytes32 indexed accountHash)
func (_WalletPayments *WalletPaymentsFilterer) WatchAccountFeeScheduleCleared(opts *bind.WatchOpts, sink chan<- *WalletPaymentsAccountFeeScheduleCleared, walletId [][32]byte, accountHash [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "AccountFeeScheduleCleared", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsAccountFeeScheduleCleared)
				if err := _WalletPayments.contract.UnpackLog(event, "AccountFeeScheduleCleared", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAccountFeeScheduleCleared is a log parse operation binding the contract event 0x18d9a4070c6c57ccbfe4292f39e0c4fc4bed1d8d0883929da2859c0c512a145f.
//
// Solidity: event AccountFeeScheduleCleared(bytes32 indexed walletId, bytes32 indexed accountHash)
func (_WalletPayments *WalletPaymentsFilterer) ParseAccountFeeScheduleCleared(log types.Log) (*WalletPaymentsAccountFeeScheduleCleared, error) {
	event := new(WalletPaymentsAccountFeeScheduleCleared)
	if err := _WalletPayments.contract.UnpackLog(event, "AccountFeeScheduleCleared", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsAccountFeeScheduleSetIterator is returned from FilterAccountFeeScheduleSet and is used to iterate over the raw logs and unpacked data for AccountFeeScheduleSet events raised by the WalletPayments contract.
type WalletPaymentsAccountFeeScheduleSetIterator struct {
	Event *WalletPaymentsAccountFeeScheduleSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsAccountFeeScheduleSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsAccountFeeScheduleSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsAccountFeeScheduleSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsAccountFeeScheduleSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsAccountFeeScheduleSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsAccountFeeScheduleSet represents a AccountFeeScheduleSet event raised by the WalletPayments contract.
type WalletPaymentsAccountFeeScheduleSet struct {
	WalletId    [32]byte
	AccountHash [32]byte
	FeeSchedule []FeeScheduleEntry
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAccountFeeScheduleSet is a free log retrieval operation binding the contract event 0xba14c7c21f06e2541defef7297fd1ec76a70710969054bc6143e999ea2b50ed3.
//
// Solidity: event AccountFeeScheduleSet(bytes32 indexed walletId, bytes32 indexed accountHash, (int16,uint16)[] feeSchedule)
func (_WalletPayments *WalletPaymentsFilterer) FilterAccountFeeScheduleSet(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte) (*WalletPaymentsAccountFeeScheduleSetIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "AccountFeeScheduleSet", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsAccountFeeScheduleSetIterator{contract: _WalletPayments.contract, event: "AccountFeeScheduleSet", logs: logs, sub: sub}, nil
}

// WatchAccountFeeScheduleSet is a free log subscription operation binding the contract event 0xba14c7c21f06e2541defef7297fd1ec76a70710969054bc6143e999ea2b50ed3.
//
// Solidity: event AccountFeeScheduleSet(bytes32 indexed walletId, bytes32 indexed accountHash, (int16,uint16)[] feeSchedule)
func (_WalletPayments *WalletPaymentsFilterer) WatchAccountFeeScheduleSet(opts *bind.WatchOpts, sink chan<- *WalletPaymentsAccountFeeScheduleSet, walletId [][32]byte, accountHash [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "AccountFeeScheduleSet", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsAccountFeeScheduleSet)
				if err := _WalletPayments.contract.UnpackLog(event, "AccountFeeScheduleSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAccountFeeScheduleSet is a log parse operation binding the contract event 0xba14c7c21f06e2541defef7297fd1ec76a70710969054bc6143e999ea2b50ed3.
//
// Solidity: event AccountFeeScheduleSet(bytes32 indexed walletId, bytes32 indexed accountHash, (int16,uint16)[] feeSchedule)
func (_WalletPayments *WalletPaymentsFilterer) ParseAccountFeeScheduleSet(log types.Log) (*WalletPaymentsAccountFeeScheduleSet, error) {
	event := new(WalletPaymentsAccountFeeScheduleSet)
	if err := _WalletPayments.contract.UnpackLog(event, "AccountFeeScheduleSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsAccountProposersSetIterator is returned from FilterAccountProposersSet and is used to iterate over the raw logs and unpacked data for AccountProposersSet events raised by the WalletPayments contract.
type WalletPaymentsAccountProposersSetIterator struct {
	Event *WalletPaymentsAccountProposersSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsAccountProposersSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsAccountProposersSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsAccountProposersSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsAccountProposersSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsAccountProposersSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsAccountProposersSet represents a AccountProposersSet event raised by the WalletPayments contract.
type WalletPaymentsAccountProposersSet struct {
	WalletId    [32]byte
	AccountHash [32]byte
	Proposers   []common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAccountProposersSet is a free log retrieval operation binding the contract event 0x81ff3aa118087ca2dc2375386adfdbb9e3f6051db9feee4dee8748f50d35b5fc.
//
// Solidity: event AccountProposersSet(bytes32 indexed walletId, bytes32 indexed accountHash, address[] proposers)
func (_WalletPayments *WalletPaymentsFilterer) FilterAccountProposersSet(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte) (*WalletPaymentsAccountProposersSetIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "AccountProposersSet", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsAccountProposersSetIterator{contract: _WalletPayments.contract, event: "AccountProposersSet", logs: logs, sub: sub}, nil
}

// WatchAccountProposersSet is a free log subscription operation binding the contract event 0x81ff3aa118087ca2dc2375386adfdbb9e3f6051db9feee4dee8748f50d35b5fc.
//
// Solidity: event AccountProposersSet(bytes32 indexed walletId, bytes32 indexed accountHash, address[] proposers)
func (_WalletPayments *WalletPaymentsFilterer) WatchAccountProposersSet(opts *bind.WatchOpts, sink chan<- *WalletPaymentsAccountProposersSet, walletId [][32]byte, accountHash [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "AccountProposersSet", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsAccountProposersSet)
				if err := _WalletPayments.contract.UnpackLog(event, "AccountProposersSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAccountProposersSet is a log parse operation binding the contract event 0x81ff3aa118087ca2dc2375386adfdbb9e3f6051db9feee4dee8748f50d35b5fc.
//
// Solidity: event AccountProposersSet(bytes32 indexed walletId, bytes32 indexed accountHash, address[] proposers)
func (_WalletPayments *WalletPaymentsFilterer) ParseAccountProposersSet(log types.Log) (*WalletPaymentsAccountProposersSet, error) {
	event := new(WalletPaymentsAccountProposersSet)
	if err := _WalletPayments.contract.UnpackLog(event, "AccountProposersSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsAttemptReplacedIterator is returned from FilterAttemptReplaced and is used to iterate over the raw logs and unpacked data for AttemptReplaced events raised by the WalletPayments contract.
type WalletPaymentsAttemptReplacedIterator struct {
	Event *WalletPaymentsAttemptReplaced // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsAttemptReplacedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsAttemptReplaced)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsAttemptReplaced)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsAttemptReplacedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsAttemptReplacedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsAttemptReplaced represents a AttemptReplaced event raised by the WalletPayments contract.
type WalletPaymentsAttemptReplaced struct {
	WalletId            [32]byte
	AccountHash         [32]byte
	SequencePosition    uint64
	Attempt             uint32
	NullifiedPaymentIds []uint64
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterAttemptReplaced is a free log retrieval operation binding the contract event 0x645e9ee3cab1d0e96bfc697308093c754e514dec0c55882526b2404019829938.
//
// Solidity: event AttemptReplaced(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint64[] nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsFilterer) FilterAttemptReplaced(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsAttemptReplacedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "AttemptReplaced", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsAttemptReplacedIterator{contract: _WalletPayments.contract, event: "AttemptReplaced", logs: logs, sub: sub}, nil
}

// WatchAttemptReplaced is a free log subscription operation binding the contract event 0x645e9ee3cab1d0e96bfc697308093c754e514dec0c55882526b2404019829938.
//
// Solidity: event AttemptReplaced(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint64[] nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsFilterer) WatchAttemptReplaced(opts *bind.WatchOpts, sink chan<- *WalletPaymentsAttemptReplaced, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "AttemptReplaced", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsAttemptReplaced)
				if err := _WalletPayments.contract.UnpackLog(event, "AttemptReplaced", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAttemptReplaced is a log parse operation binding the contract event 0x645e9ee3cab1d0e96bfc697308093c754e514dec0c55882526b2404019829938.
//
// Solidity: event AttemptReplaced(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint64[] nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsFilterer) ParseAttemptReplaced(log types.Log) (*WalletPaymentsAttemptReplaced, error) {
	event := new(WalletPaymentsAttemptReplaced)
	if err := _WalletPayments.contract.UnpackLog(event, "AttemptReplaced", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsBtcAccountAddedIterator is returned from FilterBtcAccountAdded and is used to iterate over the raw logs and unpacked data for BtcAccountAdded events raised by the WalletPayments contract.
type WalletPaymentsBtcAccountAddedIterator struct {
	Event *WalletPaymentsBtcAccountAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsBtcAccountAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsBtcAccountAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsBtcAccountAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsBtcAccountAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsBtcAccountAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsBtcAccountAdded represents a BtcAccountAdded event raised by the WalletPayments contract.
type WalletPaymentsBtcAccountAdded struct {
	WalletRegistry       common.Address
	WalletId             [32]byte
	AccountHash          [32]byte
	SourceId             [32]byte
	AccountAddress       string
	ChangeAddress        string
	AccountIndex         uint32
	AnchorCount          uint32
	AuthorizationAddress common.Address
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterBtcAccountAdded is a free log retrieval operation binding the contract event 0xac7f325fadd45baa9a5509ba6d88e77efb56c22c15fd1cd9504ea103af3d6b2a.
//
// Solidity: event BtcAccountAdded(address indexed walletRegistry, bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 sourceId, string accountAddress, string changeAddress, uint32 accountIndex, uint32 anchorCount, address authorizationAddress)
func (_WalletPayments *WalletPaymentsFilterer) FilterBtcAccountAdded(opts *bind.FilterOpts, walletRegistry []common.Address, walletId [][32]byte, accountHash [][32]byte) (*WalletPaymentsBtcAccountAddedIterator, error) {

	var walletRegistryRule []interface{}
	for _, walletRegistryItem := range walletRegistry {
		walletRegistryRule = append(walletRegistryRule, walletRegistryItem)
	}
	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "BtcAccountAdded", walletRegistryRule, walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsBtcAccountAddedIterator{contract: _WalletPayments.contract, event: "BtcAccountAdded", logs: logs, sub: sub}, nil
}

// WatchBtcAccountAdded is a free log subscription operation binding the contract event 0xac7f325fadd45baa9a5509ba6d88e77efb56c22c15fd1cd9504ea103af3d6b2a.
//
// Solidity: event BtcAccountAdded(address indexed walletRegistry, bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 sourceId, string accountAddress, string changeAddress, uint32 accountIndex, uint32 anchorCount, address authorizationAddress)
func (_WalletPayments *WalletPaymentsFilterer) WatchBtcAccountAdded(opts *bind.WatchOpts, sink chan<- *WalletPaymentsBtcAccountAdded, walletRegistry []common.Address, walletId [][32]byte, accountHash [][32]byte) (event.Subscription, error) {

	var walletRegistryRule []interface{}
	for _, walletRegistryItem := range walletRegistry {
		walletRegistryRule = append(walletRegistryRule, walletRegistryItem)
	}
	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "BtcAccountAdded", walletRegistryRule, walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsBtcAccountAdded)
				if err := _WalletPayments.contract.UnpackLog(event, "BtcAccountAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBtcAccountAdded is a log parse operation binding the contract event 0xac7f325fadd45baa9a5509ba6d88e77efb56c22c15fd1cd9504ea103af3d6b2a.
//
// Solidity: event BtcAccountAdded(address indexed walletRegistry, bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 sourceId, string accountAddress, string changeAddress, uint32 accountIndex, uint32 anchorCount, address authorizationAddress)
func (_WalletPayments *WalletPaymentsFilterer) ParseBtcAccountAdded(log types.Log) (*WalletPaymentsBtcAccountAdded, error) {
	event := new(WalletPaymentsBtcAccountAdded)
	if err := _WalletPayments.contract.UnpackLog(event, "BtcAccountAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsBtcAnchorsAddedIterator is returned from FilterBtcAnchorsAdded and is used to iterate over the raw logs and unpacked data for BtcAnchorsAdded events raised by the WalletPayments contract.
type WalletPaymentsBtcAnchorsAddedIterator struct {
	Event *WalletPaymentsBtcAnchorsAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsBtcAnchorsAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsBtcAnchorsAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsBtcAnchorsAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsBtcAnchorsAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsBtcAnchorsAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsBtcAnchorsAdded represents a BtcAnchorsAdded event raised by the WalletPayments contract.
type WalletPaymentsBtcAnchorsAdded struct {
	WalletRegistry common.Address
	WalletId       [32]byte
	AccountHash    [32]byte
	SourceId       [32]byte
	AccountAddress string
	AccountIndex   uint32
	AnchorCount    uint32
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterBtcAnchorsAdded is a free log retrieval operation binding the contract event 0xfccdb670e2b51dda6388bef72ba65ffb03769b6847c40f9c032744bcd25b998d.
//
// Solidity: event BtcAnchorsAdded(address indexed walletRegistry, bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 sourceId, string accountAddress, uint32 accountIndex, uint32 anchorCount)
func (_WalletPayments *WalletPaymentsFilterer) FilterBtcAnchorsAdded(opts *bind.FilterOpts, walletRegistry []common.Address, walletId [][32]byte, accountHash [][32]byte) (*WalletPaymentsBtcAnchorsAddedIterator, error) {

	var walletRegistryRule []interface{}
	for _, walletRegistryItem := range walletRegistry {
		walletRegistryRule = append(walletRegistryRule, walletRegistryItem)
	}
	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "BtcAnchorsAdded", walletRegistryRule, walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsBtcAnchorsAddedIterator{contract: _WalletPayments.contract, event: "BtcAnchorsAdded", logs: logs, sub: sub}, nil
}

// WatchBtcAnchorsAdded is a free log subscription operation binding the contract event 0xfccdb670e2b51dda6388bef72ba65ffb03769b6847c40f9c032744bcd25b998d.
//
// Solidity: event BtcAnchorsAdded(address indexed walletRegistry, bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 sourceId, string accountAddress, uint32 accountIndex, uint32 anchorCount)
func (_WalletPayments *WalletPaymentsFilterer) WatchBtcAnchorsAdded(opts *bind.WatchOpts, sink chan<- *WalletPaymentsBtcAnchorsAdded, walletRegistry []common.Address, walletId [][32]byte, accountHash [][32]byte) (event.Subscription, error) {

	var walletRegistryRule []interface{}
	for _, walletRegistryItem := range walletRegistry {
		walletRegistryRule = append(walletRegistryRule, walletRegistryItem)
	}
	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "BtcAnchorsAdded", walletRegistryRule, walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsBtcAnchorsAdded)
				if err := _WalletPayments.contract.UnpackLog(event, "BtcAnchorsAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBtcAnchorsAdded is a log parse operation binding the contract event 0xfccdb670e2b51dda6388bef72ba65ffb03769b6847c40f9c032744bcd25b998d.
//
// Solidity: event BtcAnchorsAdded(address indexed walletRegistry, bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 sourceId, string accountAddress, uint32 accountIndex, uint32 anchorCount)
func (_WalletPayments *WalletPaymentsFilterer) ParseBtcAnchorsAdded(log types.Log) (*WalletPaymentsBtcAnchorsAdded, error) {
	event := new(WalletPaymentsBtcAnchorsAdded)
	if err := _WalletPayments.contract.UnpackLog(event, "BtcAnchorsAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsBtcAttemptSettledIterator is returned from FilterBtcAttemptSettled and is used to iterate over the raw logs and unpacked data for BtcAttemptSettled events raised by the WalletPayments contract.
type WalletPaymentsBtcAttemptSettledIterator struct {
	Event *WalletPaymentsBtcAttemptSettled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsBtcAttemptSettledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsBtcAttemptSettled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsBtcAttemptSettled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsBtcAttemptSettledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsBtcAttemptSettledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsBtcAttemptSettled represents a BtcAttemptSettled event raised by the WalletPayments contract.
type WalletPaymentsBtcAttemptSettled struct {
	WalletId         [32]byte
	AccountHash      [32]byte
	SequencePosition uint64
	Attempt          uint32
	AnchorIndex      uint32
	Nonce            uint64
	Txid             [32]byte
	NextAnchorTxid   [32]byte
	NextAnchorVout   uint32
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterBtcAttemptSettled is a free log retrieval operation binding the contract event 0x96de0aaf08f579f8592f1496f8940788c90a0c1b8caac9e6853b4ef1d5ec2aa4.
//
// Solidity: event BtcAttemptSettled(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint32 anchorIndex, uint64 nonce, bytes32 txid, bytes32 nextAnchorTxid, uint32 nextAnchorVout)
func (_WalletPayments *WalletPaymentsFilterer) FilterBtcAttemptSettled(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsBtcAttemptSettledIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "BtcAttemptSettled", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsBtcAttemptSettledIterator{contract: _WalletPayments.contract, event: "BtcAttemptSettled", logs: logs, sub: sub}, nil
}

// WatchBtcAttemptSettled is a free log subscription operation binding the contract event 0x96de0aaf08f579f8592f1496f8940788c90a0c1b8caac9e6853b4ef1d5ec2aa4.
//
// Solidity: event BtcAttemptSettled(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint32 anchorIndex, uint64 nonce, bytes32 txid, bytes32 nextAnchorTxid, uint32 nextAnchorVout)
func (_WalletPayments *WalletPaymentsFilterer) WatchBtcAttemptSettled(opts *bind.WatchOpts, sink chan<- *WalletPaymentsBtcAttemptSettled, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "BtcAttemptSettled", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsBtcAttemptSettled)
				if err := _WalletPayments.contract.UnpackLog(event, "BtcAttemptSettled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBtcAttemptSettled is a log parse operation binding the contract event 0x96de0aaf08f579f8592f1496f8940788c90a0c1b8caac9e6853b4ef1d5ec2aa4.
//
// Solidity: event BtcAttemptSettled(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint32 anchorIndex, uint64 nonce, bytes32 txid, bytes32 nextAnchorTxid, uint32 nextAnchorVout)
func (_WalletPayments *WalletPaymentsFilterer) ParseBtcAttemptSettled(log types.Log) (*WalletPaymentsBtcAttemptSettled, error) {
	event := new(WalletPaymentsBtcAttemptSettled)
	if err := _WalletPayments.contract.UnpackLog(event, "BtcAttemptSettled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsBtcBlockReferenceRecordedIterator is returned from FilterBtcBlockReferenceRecorded and is used to iterate over the raw logs and unpacked data for BtcBlockReferenceRecorded events raised by the WalletPayments contract.
type WalletPaymentsBtcBlockReferenceRecordedIterator struct {
	Event *WalletPaymentsBtcBlockReferenceRecorded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsBtcBlockReferenceRecordedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsBtcBlockReferenceRecorded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsBtcBlockReferenceRecorded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsBtcBlockReferenceRecordedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsBtcBlockReferenceRecordedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsBtcBlockReferenceRecorded represents a BtcBlockReferenceRecorded event raised by the WalletPayments contract.
type WalletPaymentsBtcBlockReferenceRecorded struct {
	SourceId       [32]byte
	BlockReference IBtcParamsBtcBlockReference
	AttestedAt     uint64
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterBtcBlockReferenceRecorded is a free log retrieval operation binding the contract event 0x570343b2f1d8fd40ecb21cf0ea5016b923c74610e9a7450d165974ab49b19a60.
//
// Solidity: event BtcBlockReferenceRecorded(bytes32 indexed sourceId, (bytes32,uint32,uint64,uint64) blockReference, uint64 attestedAt)
func (_WalletPayments *WalletPaymentsFilterer) FilterBtcBlockReferenceRecorded(opts *bind.FilterOpts, sourceId [][32]byte) (*WalletPaymentsBtcBlockReferenceRecordedIterator, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "BtcBlockReferenceRecorded", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsBtcBlockReferenceRecordedIterator{contract: _WalletPayments.contract, event: "BtcBlockReferenceRecorded", logs: logs, sub: sub}, nil
}

// WatchBtcBlockReferenceRecorded is a free log subscription operation binding the contract event 0x570343b2f1d8fd40ecb21cf0ea5016b923c74610e9a7450d165974ab49b19a60.
//
// Solidity: event BtcBlockReferenceRecorded(bytes32 indexed sourceId, (bytes32,uint32,uint64,uint64) blockReference, uint64 attestedAt)
func (_WalletPayments *WalletPaymentsFilterer) WatchBtcBlockReferenceRecorded(opts *bind.WatchOpts, sink chan<- *WalletPaymentsBtcBlockReferenceRecorded, sourceId [][32]byte) (event.Subscription, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "BtcBlockReferenceRecorded", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsBtcBlockReferenceRecorded)
				if err := _WalletPayments.contract.UnpackLog(event, "BtcBlockReferenceRecorded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBtcBlockReferenceRecorded is a log parse operation binding the contract event 0x570343b2f1d8fd40ecb21cf0ea5016b923c74610e9a7450d165974ab49b19a60.
//
// Solidity: event BtcBlockReferenceRecorded(bytes32 indexed sourceId, (bytes32,uint32,uint64,uint64) blockReference, uint64 attestedAt)
func (_WalletPayments *WalletPaymentsFilterer) ParseBtcBlockReferenceRecorded(log types.Log) (*WalletPaymentsBtcBlockReferenceRecorded, error) {
	event := new(WalletPaymentsBtcBlockReferenceRecorded)
	if err := _WalletPayments.contract.UnpackLog(event, "BtcBlockReferenceRecorded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsBtcConsensusParamsSetIterator is returned from FilterBtcConsensusParamsSet and is used to iterate over the raw logs and unpacked data for BtcConsensusParamsSet events raised by the WalletPayments contract.
type WalletPaymentsBtcConsensusParamsSetIterator struct {
	Event *WalletPaymentsBtcConsensusParamsSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsBtcConsensusParamsSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsBtcConsensusParamsSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsBtcConsensusParamsSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsBtcConsensusParamsSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsBtcConsensusParamsSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsBtcConsensusParamsSet represents a BtcConsensusParamsSet event raised by the WalletPayments contract.
type WalletPaymentsBtcConsensusParamsSet struct {
	SourceId [32]byte
	Params   IBtcParamsBtcConsensusParams
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterBtcConsensusParamsSet is a free log retrieval operation binding the contract event 0xba02a264292967d86a07e745c9e285d9276feb6270f8e27d9a40e67281fdbbd9.
//
// Solidity: event BtcConsensusParamsSet(bytes32 indexed sourceId, (uint8,uint32,uint16,uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint32,uint16,uint8,uint16,uint16,uint32) params)
func (_WalletPayments *WalletPaymentsFilterer) FilterBtcConsensusParamsSet(opts *bind.FilterOpts, sourceId [][32]byte) (*WalletPaymentsBtcConsensusParamsSetIterator, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "BtcConsensusParamsSet", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsBtcConsensusParamsSetIterator{contract: _WalletPayments.contract, event: "BtcConsensusParamsSet", logs: logs, sub: sub}, nil
}

// WatchBtcConsensusParamsSet is a free log subscription operation binding the contract event 0xba02a264292967d86a07e745c9e285d9276feb6270f8e27d9a40e67281fdbbd9.
//
// Solidity: event BtcConsensusParamsSet(bytes32 indexed sourceId, (uint8,uint32,uint16,uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint32,uint16,uint8,uint16,uint16,uint32) params)
func (_WalletPayments *WalletPaymentsFilterer) WatchBtcConsensusParamsSet(opts *bind.WatchOpts, sink chan<- *WalletPaymentsBtcConsensusParamsSet, sourceId [][32]byte) (event.Subscription, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "BtcConsensusParamsSet", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsBtcConsensusParamsSet)
				if err := _WalletPayments.contract.UnpackLog(event, "BtcConsensusParamsSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBtcConsensusParamsSet is a log parse operation binding the contract event 0xba02a264292967d86a07e745c9e285d9276feb6270f8e27d9a40e67281fdbbd9.
//
// Solidity: event BtcConsensusParamsSet(bytes32 indexed sourceId, (uint8,uint32,uint16,uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint8,uint32,uint16,uint8,uint16,uint16,uint32) params)
func (_WalletPayments *WalletPaymentsFilterer) ParseBtcConsensusParamsSet(log types.Log) (*WalletPaymentsBtcConsensusParamsSet, error) {
	event := new(WalletPaymentsBtcConsensusParamsSet)
	if err := _WalletPayments.contract.UnpackLog(event, "BtcConsensusParamsSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsBtcEscrowEmittedIterator is returned from FilterBtcEscrowEmitted and is used to iterate over the raw logs and unpacked data for BtcEscrowEmitted events raised by the WalletPayments contract.
type WalletPaymentsBtcEscrowEmittedIterator struct {
	Event *WalletPaymentsBtcEscrowEmitted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsBtcEscrowEmittedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsBtcEscrowEmitted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsBtcEscrowEmitted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsBtcEscrowEmittedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsBtcEscrowEmittedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsBtcEscrowEmitted represents a BtcEscrowEmitted event raised by the WalletPayments contract.
type WalletPaymentsBtcEscrowEmitted struct {
	WalletId         [32]byte
	AccountHash      [32]byte
	SequencePosition uint64
	PreimageHash     [32]byte
	Amount           uint64
	ExpiresAt        uint64
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterBtcEscrowEmitted is a free log retrieval operation binding the contract event 0x4ef1a00087ee35c854259f7874794771765bfb9428f329bf06f7f4f686916fdd.
//
// Solidity: event BtcEscrowEmitted(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, bytes32 preimageHash, uint64 amount, uint64 expiresAt)
func (_WalletPayments *WalletPaymentsFilterer) FilterBtcEscrowEmitted(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsBtcEscrowEmittedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "BtcEscrowEmitted", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsBtcEscrowEmittedIterator{contract: _WalletPayments.contract, event: "BtcEscrowEmitted", logs: logs, sub: sub}, nil
}

// WatchBtcEscrowEmitted is a free log subscription operation binding the contract event 0x4ef1a00087ee35c854259f7874794771765bfb9428f329bf06f7f4f686916fdd.
//
// Solidity: event BtcEscrowEmitted(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, bytes32 preimageHash, uint64 amount, uint64 expiresAt)
func (_WalletPayments *WalletPaymentsFilterer) WatchBtcEscrowEmitted(opts *bind.WatchOpts, sink chan<- *WalletPaymentsBtcEscrowEmitted, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "BtcEscrowEmitted", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsBtcEscrowEmitted)
				if err := _WalletPayments.contract.UnpackLog(event, "BtcEscrowEmitted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBtcEscrowEmitted is a log parse operation binding the contract event 0x4ef1a00087ee35c854259f7874794771765bfb9428f329bf06f7f4f686916fdd.
//
// Solidity: event BtcEscrowEmitted(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, bytes32 preimageHash, uint64 amount, uint64 expiresAt)
func (_WalletPayments *WalletPaymentsFilterer) ParseBtcEscrowEmitted(log types.Log) (*WalletPaymentsBtcEscrowEmitted, error) {
	event := new(WalletPaymentsBtcEscrowEmitted)
	if err := _WalletPayments.contract.UnpackLog(event, "BtcEscrowEmitted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsCspFeeForwardedIterator is returned from FilterCspFeeForwarded and is used to iterate over the raw logs and unpacked data for CspFeeForwarded events raised by the WalletPayments contract.
type WalletPaymentsCspFeeForwardedIterator struct {
	Event *WalletPaymentsCspFeeForwarded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsCspFeeForwardedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsCspFeeForwarded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsCspFeeForwarded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsCspFeeForwardedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsCspFeeForwardedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsCspFeeForwarded represents a CspFeeForwarded event raised by the WalletPayments contract.
type WalletPaymentsCspFeeForwarded struct {
	WalletId         [32]byte
	AccountHash      [32]byte
	OpCommand        [32]byte
	Id               uint64
	ClaimBackAddress common.Address
	Value            *big.Int
	RewardEpochId    *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterCspFeeForwarded is a free log retrieval operation binding the contract event 0x69664e698b5201012518e2e8425738da21245faa5bbe4f6990514f5b62fd8bf1.
//
// Solidity: event CspFeeForwarded(bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 indexed opCommand, uint64 id, address claimBackAddress, uint256 value, uint24 rewardEpochId)
func (_WalletPayments *WalletPaymentsFilterer) FilterCspFeeForwarded(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, opCommand [][32]byte) (*WalletPaymentsCspFeeForwardedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var opCommandRule []interface{}
	for _, opCommandItem := range opCommand {
		opCommandRule = append(opCommandRule, opCommandItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "CspFeeForwarded", walletIdRule, accountHashRule, opCommandRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsCspFeeForwardedIterator{contract: _WalletPayments.contract, event: "CspFeeForwarded", logs: logs, sub: sub}, nil
}

// WatchCspFeeForwarded is a free log subscription operation binding the contract event 0x69664e698b5201012518e2e8425738da21245faa5bbe4f6990514f5b62fd8bf1.
//
// Solidity: event CspFeeForwarded(bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 indexed opCommand, uint64 id, address claimBackAddress, uint256 value, uint24 rewardEpochId)
func (_WalletPayments *WalletPaymentsFilterer) WatchCspFeeForwarded(opts *bind.WatchOpts, sink chan<- *WalletPaymentsCspFeeForwarded, walletId [][32]byte, accountHash [][32]byte, opCommand [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var opCommandRule []interface{}
	for _, opCommandItem := range opCommand {
		opCommandRule = append(opCommandRule, opCommandItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "CspFeeForwarded", walletIdRule, accountHashRule, opCommandRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsCspFeeForwarded)
				if err := _WalletPayments.contract.UnpackLog(event, "CspFeeForwarded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCspFeeForwarded is a log parse operation binding the contract event 0x69664e698b5201012518e2e8425738da21245faa5bbe4f6990514f5b62fd8bf1.
//
// Solidity: event CspFeeForwarded(bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 indexed opCommand, uint64 id, address claimBackAddress, uint256 value, uint24 rewardEpochId)
func (_WalletPayments *WalletPaymentsFilterer) ParseCspFeeForwarded(log types.Log) (*WalletPaymentsCspFeeForwarded, error) {
	event := new(WalletPaymentsCspFeeForwarded)
	if err := _WalletPayments.contract.UnpackLog(event, "CspFeeForwarded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsCspSourceSettingsSetIterator is returned from FilterCspSourceSettingsSet and is used to iterate over the raw logs and unpacked data for CspSourceSettingsSet events raised by the WalletPayments contract.
type WalletPaymentsCspSourceSettingsSetIterator struct {
	Event *WalletPaymentsCspSourceSettingsSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsCspSourceSettingsSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsCspSourceSettingsSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsCspSourceSettingsSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsCspSourceSettingsSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsCspSourceSettingsSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsCspSourceSettingsSet represents a CspSourceSettingsSet event raised by the WalletPayments contract.
type WalletPaymentsCspSourceSettingsSet struct {
	SourceId [32]byte
	Settings ICspProposalsCspSourceSettings
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterCspSourceSettingsSet is a free log retrieval operation binding the contract event 0x2142f4036227780613ac0e6e0cb1abce5f344be652072b0ca41d81d408518ad4.
//
// Solidity: event CspSourceSettingsSet(bytes32 indexed sourceId, (uint16,uint8,uint128) settings)
func (_WalletPayments *WalletPaymentsFilterer) FilterCspSourceSettingsSet(opts *bind.FilterOpts, sourceId [][32]byte) (*WalletPaymentsCspSourceSettingsSetIterator, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "CspSourceSettingsSet", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsCspSourceSettingsSetIterator{contract: _WalletPayments.contract, event: "CspSourceSettingsSet", logs: logs, sub: sub}, nil
}

// WatchCspSourceSettingsSet is a free log subscription operation binding the contract event 0x2142f4036227780613ac0e6e0cb1abce5f344be652072b0ca41d81d408518ad4.
//
// Solidity: event CspSourceSettingsSet(bytes32 indexed sourceId, (uint16,uint8,uint128) settings)
func (_WalletPayments *WalletPaymentsFilterer) WatchCspSourceSettingsSet(opts *bind.WatchOpts, sink chan<- *WalletPaymentsCspSourceSettingsSet, sourceId [][32]byte) (event.Subscription, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "CspSourceSettingsSet", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsCspSourceSettingsSet)
				if err := _WalletPayments.contract.UnpackLog(event, "CspSourceSettingsSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCspSourceSettingsSet is a log parse operation binding the contract event 0x2142f4036227780613ac0e6e0cb1abce5f344be652072b0ca41d81d408518ad4.
//
// Solidity: event CspSourceSettingsSet(bytes32 indexed sourceId, (uint16,uint8,uint128) settings)
func (_WalletPayments *WalletPaymentsFilterer) ParseCspSourceSettingsSet(log types.Log) (*WalletPaymentsCspSourceSettingsSet, error) {
	event := new(WalletPaymentsCspSourceSettingsSet)
	if err := _WalletPayments.contract.UnpackLog(event, "CspSourceSettingsSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsCustodianInstructionIssuedIterator is returned from FilterCustodianInstructionIssued and is used to iterate over the raw logs and unpacked data for CustodianInstructionIssued events raised by the WalletPayments contract.
type WalletPaymentsCustodianInstructionIssuedIterator struct {
	Event *WalletPaymentsCustodianInstructionIssued // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsCustodianInstructionIssuedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsCustodianInstructionIssued)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsCustodianInstructionIssued)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsCustodianInstructionIssuedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsCustodianInstructionIssuedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsCustodianInstructionIssued represents a CustodianInstructionIssued event raised by the WalletPayments contract.
type WalletPaymentsCustodianInstructionIssued struct {
	WalletId       [32]byte
	AccountHash    [32]byte
	InstructionId  [32]byte
	WalletRegistry common.Address
	OpType         [32]byte
	OpCommand      [32]byte
	Message        []byte
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterCustodianInstructionIssued is a free log retrieval operation binding the contract event 0x050ffd083909a341c72578f1928307f18c74c1ffede19143d28e8df83d1c5811.
//
// Solidity: event CustodianInstructionIssued(bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 indexed instructionId, address walletRegistry, bytes32 opType, bytes32 opCommand, bytes message)
func (_WalletPayments *WalletPaymentsFilterer) FilterCustodianInstructionIssued(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, instructionId [][32]byte) (*WalletPaymentsCustodianInstructionIssuedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "CustodianInstructionIssued", walletIdRule, accountHashRule, instructionIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsCustodianInstructionIssuedIterator{contract: _WalletPayments.contract, event: "CustodianInstructionIssued", logs: logs, sub: sub}, nil
}

// WatchCustodianInstructionIssued is a free log subscription operation binding the contract event 0x050ffd083909a341c72578f1928307f18c74c1ffede19143d28e8df83d1c5811.
//
// Solidity: event CustodianInstructionIssued(bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 indexed instructionId, address walletRegistry, bytes32 opType, bytes32 opCommand, bytes message)
func (_WalletPayments *WalletPaymentsFilterer) WatchCustodianInstructionIssued(opts *bind.WatchOpts, sink chan<- *WalletPaymentsCustodianInstructionIssued, walletId [][32]byte, accountHash [][32]byte, instructionId [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "CustodianInstructionIssued", walletIdRule, accountHashRule, instructionIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsCustodianInstructionIssued)
				if err := _WalletPayments.contract.UnpackLog(event, "CustodianInstructionIssued", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCustodianInstructionIssued is a log parse operation binding the contract event 0x050ffd083909a341c72578f1928307f18c74c1ffede19143d28e8df83d1c5811.
//
// Solidity: event CustodianInstructionIssued(bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 indexed instructionId, address walletRegistry, bytes32 opType, bytes32 opCommand, bytes message)
func (_WalletPayments *WalletPaymentsFilterer) ParseCustodianInstructionIssued(log types.Log) (*WalletPaymentsCustodianInstructionIssued, error) {
	event := new(WalletPaymentsCustodianInstructionIssued)
	if err := _WalletPayments.contract.UnpackLog(event, "CustodianInstructionIssued", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsDefaultProposersAddedIterator is returned from FilterDefaultProposersAdded and is used to iterate over the raw logs and unpacked data for DefaultProposersAdded events raised by the WalletPayments contract.
type WalletPaymentsDefaultProposersAddedIterator struct {
	Event *WalletPaymentsDefaultProposersAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsDefaultProposersAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsDefaultProposersAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsDefaultProposersAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsDefaultProposersAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsDefaultProposersAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsDefaultProposersAdded represents a DefaultProposersAdded event raised by the WalletPayments contract.
type WalletPaymentsDefaultProposersAdded struct {
	SourceId  [32]byte
	Proposers []common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDefaultProposersAdded is a free log retrieval operation binding the contract event 0x64a10b73e0ac7d0d80a728d19a51f8146751b211e148fafae8144c9b163e2fb4.
//
// Solidity: event DefaultProposersAdded(bytes32 indexed sourceId, address[] proposers)
func (_WalletPayments *WalletPaymentsFilterer) FilterDefaultProposersAdded(opts *bind.FilterOpts, sourceId [][32]byte) (*WalletPaymentsDefaultProposersAddedIterator, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "DefaultProposersAdded", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsDefaultProposersAddedIterator{contract: _WalletPayments.contract, event: "DefaultProposersAdded", logs: logs, sub: sub}, nil
}

// WatchDefaultProposersAdded is a free log subscription operation binding the contract event 0x64a10b73e0ac7d0d80a728d19a51f8146751b211e148fafae8144c9b163e2fb4.
//
// Solidity: event DefaultProposersAdded(bytes32 indexed sourceId, address[] proposers)
func (_WalletPayments *WalletPaymentsFilterer) WatchDefaultProposersAdded(opts *bind.WatchOpts, sink chan<- *WalletPaymentsDefaultProposersAdded, sourceId [][32]byte) (event.Subscription, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "DefaultProposersAdded", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsDefaultProposersAdded)
				if err := _WalletPayments.contract.UnpackLog(event, "DefaultProposersAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDefaultProposersAdded is a log parse operation binding the contract event 0x64a10b73e0ac7d0d80a728d19a51f8146751b211e148fafae8144c9b163e2fb4.
//
// Solidity: event DefaultProposersAdded(bytes32 indexed sourceId, address[] proposers)
func (_WalletPayments *WalletPaymentsFilterer) ParseDefaultProposersAdded(log types.Log) (*WalletPaymentsDefaultProposersAdded, error) {
	event := new(WalletPaymentsDefaultProposersAdded)
	if err := _WalletPayments.contract.UnpackLog(event, "DefaultProposersAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsDefaultProposersRemovedIterator is returned from FilterDefaultProposersRemoved and is used to iterate over the raw logs and unpacked data for DefaultProposersRemoved events raised by the WalletPayments contract.
type WalletPaymentsDefaultProposersRemovedIterator struct {
	Event *WalletPaymentsDefaultProposersRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsDefaultProposersRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsDefaultProposersRemoved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsDefaultProposersRemoved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsDefaultProposersRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsDefaultProposersRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsDefaultProposersRemoved represents a DefaultProposersRemoved event raised by the WalletPayments contract.
type WalletPaymentsDefaultProposersRemoved struct {
	SourceId  [32]byte
	Proposers []common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDefaultProposersRemoved is a free log retrieval operation binding the contract event 0x0e69824aed79dabf6f9b3e156d26a74ee76bd6898d01d0265d84e8a28fde1493.
//
// Solidity: event DefaultProposersRemoved(bytes32 indexed sourceId, address[] proposers)
func (_WalletPayments *WalletPaymentsFilterer) FilterDefaultProposersRemoved(opts *bind.FilterOpts, sourceId [][32]byte) (*WalletPaymentsDefaultProposersRemovedIterator, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "DefaultProposersRemoved", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsDefaultProposersRemovedIterator{contract: _WalletPayments.contract, event: "DefaultProposersRemoved", logs: logs, sub: sub}, nil
}

// WatchDefaultProposersRemoved is a free log subscription operation binding the contract event 0x0e69824aed79dabf6f9b3e156d26a74ee76bd6898d01d0265d84e8a28fde1493.
//
// Solidity: event DefaultProposersRemoved(bytes32 indexed sourceId, address[] proposers)
func (_WalletPayments *WalletPaymentsFilterer) WatchDefaultProposersRemoved(opts *bind.WatchOpts, sink chan<- *WalletPaymentsDefaultProposersRemoved, sourceId [][32]byte) (event.Subscription, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "DefaultProposersRemoved", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsDefaultProposersRemoved)
				if err := _WalletPayments.contract.UnpackLog(event, "DefaultProposersRemoved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDefaultProposersRemoved is a log parse operation binding the contract event 0x0e69824aed79dabf6f9b3e156d26a74ee76bd6898d01d0265d84e8a28fde1493.
//
// Solidity: event DefaultProposersRemoved(bytes32 indexed sourceId, address[] proposers)
func (_WalletPayments *WalletPaymentsFilterer) ParseDefaultProposersRemoved(log types.Log) (*WalletPaymentsDefaultProposersRemoved, error) {
	event := new(WalletPaymentsDefaultProposersRemoved)
	if err := _WalletPayments.contract.UnpackLog(event, "DefaultProposersRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsDiamondCutIterator is returned from FilterDiamondCut and is used to iterate over the raw logs and unpacked data for DiamondCut events raised by the WalletPayments contract.
type WalletPaymentsDiamondCutIterator struct {
	Event *WalletPaymentsDiamondCut // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsDiamondCutIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsDiamondCut)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsDiamondCut)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsDiamondCutIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsDiamondCutIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsDiamondCut represents a DiamondCut event raised by the WalletPayments contract.
type WalletPaymentsDiamondCut struct {
	DiamondCut []IDiamondFacetCut
	Init       common.Address
	Calldata   []byte
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterDiamondCut is a free log retrieval operation binding the contract event 0x8faa70878671ccd212d20771b795c50af8fd3ff6cf27f4bde57e5d4de0aeb673.
//
// Solidity: event DiamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata)
func (_WalletPayments *WalletPaymentsFilterer) FilterDiamondCut(opts *bind.FilterOpts) (*WalletPaymentsDiamondCutIterator, error) {

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "DiamondCut")
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsDiamondCutIterator{contract: _WalletPayments.contract, event: "DiamondCut", logs: logs, sub: sub}, nil
}

// WatchDiamondCut is a free log subscription operation binding the contract event 0x8faa70878671ccd212d20771b795c50af8fd3ff6cf27f4bde57e5d4de0aeb673.
//
// Solidity: event DiamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata)
func (_WalletPayments *WalletPaymentsFilterer) WatchDiamondCut(opts *bind.WatchOpts, sink chan<- *WalletPaymentsDiamondCut) (event.Subscription, error) {

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "DiamondCut")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsDiamondCut)
				if err := _WalletPayments.contract.UnpackLog(event, "DiamondCut", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDiamondCut is a log parse operation binding the contract event 0x8faa70878671ccd212d20771b795c50af8fd3ff6cf27f4bde57e5d4de0aeb673.
//
// Solidity: event DiamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata)
func (_WalletPayments *WalletPaymentsFilterer) ParseDiamondCut(log types.Log) (*WalletPaymentsDiamondCut, error) {
	event := new(WalletPaymentsDiamondCut)
	if err := _WalletPayments.contract.UnpackLog(event, "DiamondCut", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsEligibleAdvancedIterator is returned from FilterEligibleAdvanced and is used to iterate over the raw logs and unpacked data for EligibleAdvanced events raised by the WalletPayments contract.
type WalletPaymentsEligibleAdvancedIterator struct {
	Event *WalletPaymentsEligibleAdvanced // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsEligibleAdvancedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsEligibleAdvanced)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsEligibleAdvanced)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsEligibleAdvancedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsEligibleAdvancedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsEligibleAdvanced represents a EligibleAdvanced event raised by the WalletPayments contract.
type WalletPaymentsEligibleAdvanced struct {
	WalletId         [32]byte
	AccountHash      [32]byte
	SequencePosition uint64
	Attempt          uint32
	Generation       uint64
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterEligibleAdvanced is a free log retrieval operation binding the contract event 0x68a8250fde6083add3ef18e547d441a5c8f1141165d79c90ea7f658b84f294ef.
//
// Solidity: event EligibleAdvanced(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint64 generation)
func (_WalletPayments *WalletPaymentsFilterer) FilterEligibleAdvanced(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsEligibleAdvancedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "EligibleAdvanced", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsEligibleAdvancedIterator{contract: _WalletPayments.contract, event: "EligibleAdvanced", logs: logs, sub: sub}, nil
}

// WatchEligibleAdvanced is a free log subscription operation binding the contract event 0x68a8250fde6083add3ef18e547d441a5c8f1141165d79c90ea7f658b84f294ef.
//
// Solidity: event EligibleAdvanced(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint64 generation)
func (_WalletPayments *WalletPaymentsFilterer) WatchEligibleAdvanced(opts *bind.WatchOpts, sink chan<- *WalletPaymentsEligibleAdvanced, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "EligibleAdvanced", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsEligibleAdvanced)
				if err := _WalletPayments.contract.UnpackLog(event, "EligibleAdvanced", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseEligibleAdvanced is a log parse operation binding the contract event 0x68a8250fde6083add3ef18e547d441a5c8f1141165d79c90ea7f658b84f294ef.
//
// Solidity: event EligibleAdvanced(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint64 generation)
func (_WalletPayments *WalletPaymentsFilterer) ParseEligibleAdvanced(log types.Log) (*WalletPaymentsEligibleAdvanced, error) {
	event := new(WalletPaymentsEligibleAdvanced)
	if err := _WalletPayments.contract.UnpackLog(event, "EligibleAdvanced", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsEscrowProfileSetIterator is returned from FilterEscrowProfileSet and is used to iterate over the raw logs and unpacked data for EscrowProfileSet events raised by the WalletPayments contract.
type WalletPaymentsEscrowProfileSetIterator struct {
	Event *WalletPaymentsEscrowProfileSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsEscrowProfileSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsEscrowProfileSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsEscrowProfileSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsEscrowProfileSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsEscrowProfileSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsEscrowProfileSet represents a EscrowProfileSet event raised by the WalletPayments contract.
type WalletPaymentsEscrowProfileSet struct {
	WalletId     [32]byte
	AccountHash  [32]byte
	Counterparty []byte
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterEscrowProfileSet is a free log retrieval operation binding the contract event 0x88fb6fae72649c3fcfd985c74bd714730c19e55211db7d0511bcb0185f7fd654.
//
// Solidity: event EscrowProfileSet(bytes32 indexed walletId, bytes32 indexed accountHash, bytes counterparty)
func (_WalletPayments *WalletPaymentsFilterer) FilterEscrowProfileSet(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte) (*WalletPaymentsEscrowProfileSetIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "EscrowProfileSet", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsEscrowProfileSetIterator{contract: _WalletPayments.contract, event: "EscrowProfileSet", logs: logs, sub: sub}, nil
}

// WatchEscrowProfileSet is a free log subscription operation binding the contract event 0x88fb6fae72649c3fcfd985c74bd714730c19e55211db7d0511bcb0185f7fd654.
//
// Solidity: event EscrowProfileSet(bytes32 indexed walletId, bytes32 indexed accountHash, bytes counterparty)
func (_WalletPayments *WalletPaymentsFilterer) WatchEscrowProfileSet(opts *bind.WatchOpts, sink chan<- *WalletPaymentsEscrowProfileSet, walletId [][32]byte, accountHash [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "EscrowProfileSet", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsEscrowProfileSet)
				if err := _WalletPayments.contract.UnpackLog(event, "EscrowProfileSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseEscrowProfileSet is a log parse operation binding the contract event 0x88fb6fae72649c3fcfd985c74bd714730c19e55211db7d0511bcb0185f7fd654.
//
// Solidity: event EscrowProfileSet(bytes32 indexed walletId, bytes32 indexed accountHash, bytes counterparty)
func (_WalletPayments *WalletPaymentsFilterer) ParseEscrowProfileSet(log types.Log) (*WalletPaymentsEscrowProfileSet, error) {
	event := new(WalletPaymentsEscrowProfileSet)
	if err := _WalletPayments.contract.UnpackLog(event, "EscrowProfileSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsFdc2ProofPolicySetIterator is returned from FilterFdc2ProofPolicySet and is used to iterate over the raw logs and unpacked data for Fdc2ProofPolicySet events raised by the WalletPayments contract.
type WalletPaymentsFdc2ProofPolicySetIterator struct {
	Event *WalletPaymentsFdc2ProofPolicySet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsFdc2ProofPolicySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsFdc2ProofPolicySet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsFdc2ProofPolicySet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsFdc2ProofPolicySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsFdc2ProofPolicySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsFdc2ProofPolicySet represents a Fdc2ProofPolicySet event raised by the WalletPayments contract.
type WalletPaymentsFdc2ProofPolicySet struct {
	Policy IFdc2ProofPolicyProofPolicy
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterFdc2ProofPolicySet is a free log retrieval operation binding the contract event 0xcce328c3f2fff0c14a01ca03c0aebd2ba1419b43bd6292211624bff9a5ed1161.
//
// Solidity: event Fdc2ProofPolicySet((uint16,uint16) policy)
func (_WalletPayments *WalletPaymentsFilterer) FilterFdc2ProofPolicySet(opts *bind.FilterOpts) (*WalletPaymentsFdc2ProofPolicySetIterator, error) {

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "Fdc2ProofPolicySet")
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsFdc2ProofPolicySetIterator{contract: _WalletPayments.contract, event: "Fdc2ProofPolicySet", logs: logs, sub: sub}, nil
}

// WatchFdc2ProofPolicySet is a free log subscription operation binding the contract event 0xcce328c3f2fff0c14a01ca03c0aebd2ba1419b43bd6292211624bff9a5ed1161.
//
// Solidity: event Fdc2ProofPolicySet((uint16,uint16) policy)
func (_WalletPayments *WalletPaymentsFilterer) WatchFdc2ProofPolicySet(opts *bind.WatchOpts, sink chan<- *WalletPaymentsFdc2ProofPolicySet) (event.Subscription, error) {

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "Fdc2ProofPolicySet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsFdc2ProofPolicySet)
				if err := _WalletPayments.contract.UnpackLog(event, "Fdc2ProofPolicySet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFdc2ProofPolicySet is a log parse operation binding the contract event 0xcce328c3f2fff0c14a01ca03c0aebd2ba1419b43bd6292211624bff9a5ed1161.
//
// Solidity: event Fdc2ProofPolicySet((uint16,uint16) policy)
func (_WalletPayments *WalletPaymentsFilterer) ParseFdc2ProofPolicySet(log types.Log) (*WalletPaymentsFdc2ProofPolicySet, error) {
	event := new(WalletPaymentsFdc2ProofPolicySet)
	if err := _WalletPayments.contract.UnpackLog(event, "Fdc2ProofPolicySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsFeePoolCreditedIterator is returned from FilterFeePoolCredited and is used to iterate over the raw logs and unpacked data for FeePoolCredited events raised by the WalletPayments contract.
type WalletPaymentsFeePoolCreditedIterator struct {
	Event *WalletPaymentsFeePoolCredited // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsFeePoolCreditedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsFeePoolCredited)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsFeePoolCredited)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsFeePoolCreditedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsFeePoolCreditedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsFeePoolCredited represents a FeePoolCredited event raised by the WalletPayments contract.
type WalletPaymentsFeePoolCredited struct {
	WalletId    [32]byte
	AccountHash [32]byte
	Amount      *big.Int
	Balance     *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterFeePoolCredited is a free log retrieval operation binding the contract event 0xe1e731a281ae6152d4d31c110eb8ecb1d8f39d02b1873f8b220ae47a33d38f78.
//
// Solidity: event FeePoolCredited(bytes32 indexed walletId, bytes32 indexed accountHash, uint256 amount, uint256 balance)
func (_WalletPayments *WalletPaymentsFilterer) FilterFeePoolCredited(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte) (*WalletPaymentsFeePoolCreditedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "FeePoolCredited", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsFeePoolCreditedIterator{contract: _WalletPayments.contract, event: "FeePoolCredited", logs: logs, sub: sub}, nil
}

// WatchFeePoolCredited is a free log subscription operation binding the contract event 0xe1e731a281ae6152d4d31c110eb8ecb1d8f39d02b1873f8b220ae47a33d38f78.
//
// Solidity: event FeePoolCredited(bytes32 indexed walletId, bytes32 indexed accountHash, uint256 amount, uint256 balance)
func (_WalletPayments *WalletPaymentsFilterer) WatchFeePoolCredited(opts *bind.WatchOpts, sink chan<- *WalletPaymentsFeePoolCredited, walletId [][32]byte, accountHash [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "FeePoolCredited", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsFeePoolCredited)
				if err := _WalletPayments.contract.UnpackLog(event, "FeePoolCredited", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFeePoolCredited is a log parse operation binding the contract event 0xe1e731a281ae6152d4d31c110eb8ecb1d8f39d02b1873f8b220ae47a33d38f78.
//
// Solidity: event FeePoolCredited(bytes32 indexed walletId, bytes32 indexed accountHash, uint256 amount, uint256 balance)
func (_WalletPayments *WalletPaymentsFilterer) ParseFeePoolCredited(log types.Log) (*WalletPaymentsFeePoolCredited, error) {
	event := new(WalletPaymentsFeePoolCredited)
	if err := _WalletPayments.contract.UnpackLog(event, "FeePoolCredited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsFeePoolDebitedIterator is returned from FilterFeePoolDebited and is used to iterate over the raw logs and unpacked data for FeePoolDebited events raised by the WalletPayments contract.
type WalletPaymentsFeePoolDebitedIterator struct {
	Event *WalletPaymentsFeePoolDebited // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsFeePoolDebitedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsFeePoolDebited)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsFeePoolDebited)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsFeePoolDebitedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsFeePoolDebitedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsFeePoolDebited represents a FeePoolDebited event raised by the WalletPayments contract.
type WalletPaymentsFeePoolDebited struct {
	WalletId         [32]byte
	AccountHash      [32]byte
	SequencePosition uint64
	Attempt          uint32
	Fee              *big.Int
	Debited          *big.Int
	Balance          *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterFeePoolDebited is a free log retrieval operation binding the contract event 0x4a100b35c7ccdc1ee657b6ee0df081d458e7b0c7a745b3809d16227489e32340.
//
// Solidity: event FeePoolDebited(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint256 fee, uint256 debited, uint256 balance)
func (_WalletPayments *WalletPaymentsFilterer) FilterFeePoolDebited(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsFeePoolDebitedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "FeePoolDebited", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsFeePoolDebitedIterator{contract: _WalletPayments.contract, event: "FeePoolDebited", logs: logs, sub: sub}, nil
}

// WatchFeePoolDebited is a free log subscription operation binding the contract event 0x4a100b35c7ccdc1ee657b6ee0df081d458e7b0c7a745b3809d16227489e32340.
//
// Solidity: event FeePoolDebited(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint256 fee, uint256 debited, uint256 balance)
func (_WalletPayments *WalletPaymentsFilterer) WatchFeePoolDebited(opts *bind.WatchOpts, sink chan<- *WalletPaymentsFeePoolDebited, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "FeePoolDebited", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsFeePoolDebited)
				if err := _WalletPayments.contract.UnpackLog(event, "FeePoolDebited", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFeePoolDebited is a log parse operation binding the contract event 0x4a100b35c7ccdc1ee657b6ee0df081d458e7b0c7a745b3809d16227489e32340.
//
// Solidity: event FeePoolDebited(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint256 fee, uint256 debited, uint256 balance)
func (_WalletPayments *WalletPaymentsFilterer) ParseFeePoolDebited(log types.Log) (*WalletPaymentsFeePoolDebited, error) {
	event := new(WalletPaymentsFeePoolDebited)
	if err := _WalletPayments.contract.UnpackLog(event, "FeePoolDebited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsFeePoolWithdrawnIterator is returned from FilterFeePoolWithdrawn and is used to iterate over the raw logs and unpacked data for FeePoolWithdrawn events raised by the WalletPayments contract.
type WalletPaymentsFeePoolWithdrawnIterator struct {
	Event *WalletPaymentsFeePoolWithdrawn // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsFeePoolWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsFeePoolWithdrawn)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsFeePoolWithdrawn)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsFeePoolWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsFeePoolWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsFeePoolWithdrawn represents a FeePoolWithdrawn event raised by the WalletPayments contract.
type WalletPaymentsFeePoolWithdrawn struct {
	WalletId    [32]byte
	AccountHash [32]byte
	Amount      *big.Int
	Balance     *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterFeePoolWithdrawn is a free log retrieval operation binding the contract event 0x9c728710db7ad420a0b69d9b1b8c7da218c1e78e0a423784ed40c40533b1cd89.
//
// Solidity: event FeePoolWithdrawn(bytes32 indexed walletId, bytes32 indexed accountHash, uint256 amount, uint256 balance)
func (_WalletPayments *WalletPaymentsFilterer) FilterFeePoolWithdrawn(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte) (*WalletPaymentsFeePoolWithdrawnIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "FeePoolWithdrawn", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsFeePoolWithdrawnIterator{contract: _WalletPayments.contract, event: "FeePoolWithdrawn", logs: logs, sub: sub}, nil
}

// WatchFeePoolWithdrawn is a free log subscription operation binding the contract event 0x9c728710db7ad420a0b69d9b1b8c7da218c1e78e0a423784ed40c40533b1cd89.
//
// Solidity: event FeePoolWithdrawn(bytes32 indexed walletId, bytes32 indexed accountHash, uint256 amount, uint256 balance)
func (_WalletPayments *WalletPaymentsFilterer) WatchFeePoolWithdrawn(opts *bind.WatchOpts, sink chan<- *WalletPaymentsFeePoolWithdrawn, walletId [][32]byte, accountHash [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "FeePoolWithdrawn", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsFeePoolWithdrawn)
				if err := _WalletPayments.contract.UnpackLog(event, "FeePoolWithdrawn", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFeePoolWithdrawn is a log parse operation binding the contract event 0x9c728710db7ad420a0b69d9b1b8c7da218c1e78e0a423784ed40c40533b1cd89.
//
// Solidity: event FeePoolWithdrawn(bytes32 indexed walletId, bytes32 indexed accountHash, uint256 amount, uint256 balance)
func (_WalletPayments *WalletPaymentsFilterer) ParseFeePoolWithdrawn(log types.Log) (*WalletPaymentsFeePoolWithdrawn, error) {
	event := new(WalletPaymentsFeePoolWithdrawn)
	if err := _WalletPayments.contract.UnpackLog(event, "FeePoolWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsFeeScheduleLimitsClearedIterator is returned from FilterFeeScheduleLimitsCleared and is used to iterate over the raw logs and unpacked data for FeeScheduleLimitsCleared events raised by the WalletPayments contract.
type WalletPaymentsFeeScheduleLimitsClearedIterator struct {
	Event *WalletPaymentsFeeScheduleLimitsCleared // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsFeeScheduleLimitsClearedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsFeeScheduleLimitsCleared)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsFeeScheduleLimitsCleared)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsFeeScheduleLimitsClearedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsFeeScheduleLimitsClearedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsFeeScheduleLimitsCleared represents a FeeScheduleLimitsCleared event raised by the WalletPayments contract.
type WalletPaymentsFeeScheduleLimitsCleared struct {
	SourceIds [][32]byte
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterFeeScheduleLimitsCleared is a free log retrieval operation binding the contract event 0x909f5ea368b3fc9ccd3de551b3fa7994d3b124c6e462cb373e2007f2bb33b876.
//
// Solidity: event FeeScheduleLimitsCleared(bytes32[] sourceIds)
func (_WalletPayments *WalletPaymentsFilterer) FilterFeeScheduleLimitsCleared(opts *bind.FilterOpts) (*WalletPaymentsFeeScheduleLimitsClearedIterator, error) {

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "FeeScheduleLimitsCleared")
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsFeeScheduleLimitsClearedIterator{contract: _WalletPayments.contract, event: "FeeScheduleLimitsCleared", logs: logs, sub: sub}, nil
}

// WatchFeeScheduleLimitsCleared is a free log subscription operation binding the contract event 0x909f5ea368b3fc9ccd3de551b3fa7994d3b124c6e462cb373e2007f2bb33b876.
//
// Solidity: event FeeScheduleLimitsCleared(bytes32[] sourceIds)
func (_WalletPayments *WalletPaymentsFilterer) WatchFeeScheduleLimitsCleared(opts *bind.WatchOpts, sink chan<- *WalletPaymentsFeeScheduleLimitsCleared) (event.Subscription, error) {

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "FeeScheduleLimitsCleared")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsFeeScheduleLimitsCleared)
				if err := _WalletPayments.contract.UnpackLog(event, "FeeScheduleLimitsCleared", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFeeScheduleLimitsCleared is a log parse operation binding the contract event 0x909f5ea368b3fc9ccd3de551b3fa7994d3b124c6e462cb373e2007f2bb33b876.
//
// Solidity: event FeeScheduleLimitsCleared(bytes32[] sourceIds)
func (_WalletPayments *WalletPaymentsFilterer) ParseFeeScheduleLimitsCleared(log types.Log) (*WalletPaymentsFeeScheduleLimitsCleared, error) {
	event := new(WalletPaymentsFeeScheduleLimitsCleared)
	if err := _WalletPayments.contract.UnpackLog(event, "FeeScheduleLimitsCleared", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsFeeScheduleLimitsSetIterator is returned from FilterFeeScheduleLimitsSet and is used to iterate over the raw logs and unpacked data for FeeScheduleLimitsSet events raised by the WalletPayments contract.
type WalletPaymentsFeeScheduleLimitsSetIterator struct {
	Event *WalletPaymentsFeeScheduleLimitsSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsFeeScheduleLimitsSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsFeeScheduleLimitsSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsFeeScheduleLimitsSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsFeeScheduleLimitsSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsFeeScheduleLimitsSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsFeeScheduleLimitsSet represents a FeeScheduleLimitsSet event raised by the WalletPayments contract.
type WalletPaymentsFeeScheduleLimitsSet struct {
	Limits []IFeeSchedulesFeeScheduleLimitsInput
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterFeeScheduleLimitsSet is a free log retrieval operation binding the contract event 0x63672f55fae0e357d1ddd718a893d12c60d4ea67e27b982a314beef5c97828c6.
//
// Solidity: event FeeScheduleLimitsSet((uint16,uint8,bytes32)[] limits)
func (_WalletPayments *WalletPaymentsFilterer) FilterFeeScheduleLimitsSet(opts *bind.FilterOpts) (*WalletPaymentsFeeScheduleLimitsSetIterator, error) {

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "FeeScheduleLimitsSet")
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsFeeScheduleLimitsSetIterator{contract: _WalletPayments.contract, event: "FeeScheduleLimitsSet", logs: logs, sub: sub}, nil
}

// WatchFeeScheduleLimitsSet is a free log subscription operation binding the contract event 0x63672f55fae0e357d1ddd718a893d12c60d4ea67e27b982a314beef5c97828c6.
//
// Solidity: event FeeScheduleLimitsSet((uint16,uint8,bytes32)[] limits)
func (_WalletPayments *WalletPaymentsFilterer) WatchFeeScheduleLimitsSet(opts *bind.WatchOpts, sink chan<- *WalletPaymentsFeeScheduleLimitsSet) (event.Subscription, error) {

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "FeeScheduleLimitsSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsFeeScheduleLimitsSet)
				if err := _WalletPayments.contract.UnpackLog(event, "FeeScheduleLimitsSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFeeScheduleLimitsSet is a log parse operation binding the contract event 0x63672f55fae0e357d1ddd718a893d12c60d4ea67e27b982a314beef5c97828c6.
//
// Solidity: event FeeScheduleLimitsSet((uint16,uint8,bytes32)[] limits)
func (_WalletPayments *WalletPaymentsFilterer) ParseFeeScheduleLimitsSet(log types.Log) (*WalletPaymentsFeeScheduleLimitsSet, error) {
	event := new(WalletPaymentsFeeScheduleLimitsSet)
	if err := _WalletPayments.contract.UnpackLog(event, "FeeScheduleLimitsSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsGovernanceCallTimelockedIterator is returned from FilterGovernanceCallTimelocked and is used to iterate over the raw logs and unpacked data for GovernanceCallTimelocked events raised by the WalletPayments contract.
type WalletPaymentsGovernanceCallTimelockedIterator struct {
	Event *WalletPaymentsGovernanceCallTimelocked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsGovernanceCallTimelockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsGovernanceCallTimelocked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsGovernanceCallTimelocked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsGovernanceCallTimelockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsGovernanceCallTimelockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsGovernanceCallTimelocked represents a GovernanceCallTimelocked event raised by the WalletPayments contract.
type WalletPaymentsGovernanceCallTimelocked struct {
	EncodedCall           []byte
	EncodedCallHash       [32]byte
	AllowedAfterTimestamp *big.Int
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterGovernanceCallTimelocked is a free log retrieval operation binding the contract event 0x8c02104dfc280f713854f25297de671710c544c58de69dbde8fb66974ce1ab9e.
//
// Solidity: event GovernanceCallTimelocked(bytes encodedCall, bytes32 encodedCallHash, uint256 allowedAfterTimestamp)
func (_WalletPayments *WalletPaymentsFilterer) FilterGovernanceCallTimelocked(opts *bind.FilterOpts) (*WalletPaymentsGovernanceCallTimelockedIterator, error) {

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "GovernanceCallTimelocked")
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsGovernanceCallTimelockedIterator{contract: _WalletPayments.contract, event: "GovernanceCallTimelocked", logs: logs, sub: sub}, nil
}

// WatchGovernanceCallTimelocked is a free log subscription operation binding the contract event 0x8c02104dfc280f713854f25297de671710c544c58de69dbde8fb66974ce1ab9e.
//
// Solidity: event GovernanceCallTimelocked(bytes encodedCall, bytes32 encodedCallHash, uint256 allowedAfterTimestamp)
func (_WalletPayments *WalletPaymentsFilterer) WatchGovernanceCallTimelocked(opts *bind.WatchOpts, sink chan<- *WalletPaymentsGovernanceCallTimelocked) (event.Subscription, error) {

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "GovernanceCallTimelocked")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsGovernanceCallTimelocked)
				if err := _WalletPayments.contract.UnpackLog(event, "GovernanceCallTimelocked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseGovernanceCallTimelocked is a log parse operation binding the contract event 0x8c02104dfc280f713854f25297de671710c544c58de69dbde8fb66974ce1ab9e.
//
// Solidity: event GovernanceCallTimelocked(bytes encodedCall, bytes32 encodedCallHash, uint256 allowedAfterTimestamp)
func (_WalletPayments *WalletPaymentsFilterer) ParseGovernanceCallTimelocked(log types.Log) (*WalletPaymentsGovernanceCallTimelocked, error) {
	event := new(WalletPaymentsGovernanceCallTimelocked)
	if err := _WalletPayments.contract.UnpackLog(event, "GovernanceCallTimelocked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsGovernanceInitialisedIterator is returned from FilterGovernanceInitialised and is used to iterate over the raw logs and unpacked data for GovernanceInitialised events raised by the WalletPayments contract.
type WalletPaymentsGovernanceInitialisedIterator struct {
	Event *WalletPaymentsGovernanceInitialised // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsGovernanceInitialisedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsGovernanceInitialised)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsGovernanceInitialised)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsGovernanceInitialisedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsGovernanceInitialisedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsGovernanceInitialised represents a GovernanceInitialised event raised by the WalletPayments contract.
type WalletPaymentsGovernanceInitialised struct {
	InitialGovernance common.Address
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterGovernanceInitialised is a free log retrieval operation binding the contract event 0x9789733827840833afc031fb2ef9ab6894271f77bad2085687cf4ae5c7bee4db.
//
// Solidity: event GovernanceInitialised(address initialGovernance)
func (_WalletPayments *WalletPaymentsFilterer) FilterGovernanceInitialised(opts *bind.FilterOpts) (*WalletPaymentsGovernanceInitialisedIterator, error) {

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "GovernanceInitialised")
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsGovernanceInitialisedIterator{contract: _WalletPayments.contract, event: "GovernanceInitialised", logs: logs, sub: sub}, nil
}

// WatchGovernanceInitialised is a free log subscription operation binding the contract event 0x9789733827840833afc031fb2ef9ab6894271f77bad2085687cf4ae5c7bee4db.
//
// Solidity: event GovernanceInitialised(address initialGovernance)
func (_WalletPayments *WalletPaymentsFilterer) WatchGovernanceInitialised(opts *bind.WatchOpts, sink chan<- *WalletPaymentsGovernanceInitialised) (event.Subscription, error) {

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "GovernanceInitialised")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsGovernanceInitialised)
				if err := _WalletPayments.contract.UnpackLog(event, "GovernanceInitialised", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseGovernanceInitialised is a log parse operation binding the contract event 0x9789733827840833afc031fb2ef9ab6894271f77bad2085687cf4ae5c7bee4db.
//
// Solidity: event GovernanceInitialised(address initialGovernance)
func (_WalletPayments *WalletPaymentsFilterer) ParseGovernanceInitialised(log types.Log) (*WalletPaymentsGovernanceInitialised, error) {
	event := new(WalletPaymentsGovernanceInitialised)
	if err := _WalletPayments.contract.UnpackLog(event, "GovernanceInitialised", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsGovernedProductionModeEnteredIterator is returned from FilterGovernedProductionModeEntered and is used to iterate over the raw logs and unpacked data for GovernedProductionModeEntered events raised by the WalletPayments contract.
type WalletPaymentsGovernedProductionModeEnteredIterator struct {
	Event *WalletPaymentsGovernedProductionModeEntered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsGovernedProductionModeEnteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsGovernedProductionModeEntered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsGovernedProductionModeEntered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsGovernedProductionModeEnteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsGovernedProductionModeEnteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsGovernedProductionModeEntered represents a GovernedProductionModeEntered event raised by the WalletPayments contract.
type WalletPaymentsGovernedProductionModeEntered struct {
	GovernanceSettings common.Address
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterGovernedProductionModeEntered is a free log retrieval operation binding the contract event 0x83af113638b5422f9e977cebc0aaf0eaf2188eb9a8baae7f9d46c42b33a1560c.
//
// Solidity: event GovernedProductionModeEntered(address governanceSettings)
func (_WalletPayments *WalletPaymentsFilterer) FilterGovernedProductionModeEntered(opts *bind.FilterOpts) (*WalletPaymentsGovernedProductionModeEnteredIterator, error) {

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "GovernedProductionModeEntered")
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsGovernedProductionModeEnteredIterator{contract: _WalletPayments.contract, event: "GovernedProductionModeEntered", logs: logs, sub: sub}, nil
}

// WatchGovernedProductionModeEntered is a free log subscription operation binding the contract event 0x83af113638b5422f9e977cebc0aaf0eaf2188eb9a8baae7f9d46c42b33a1560c.
//
// Solidity: event GovernedProductionModeEntered(address governanceSettings)
func (_WalletPayments *WalletPaymentsFilterer) WatchGovernedProductionModeEntered(opts *bind.WatchOpts, sink chan<- *WalletPaymentsGovernedProductionModeEntered) (event.Subscription, error) {

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "GovernedProductionModeEntered")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsGovernedProductionModeEntered)
				if err := _WalletPayments.contract.UnpackLog(event, "GovernedProductionModeEntered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseGovernedProductionModeEntered is a log parse operation binding the contract event 0x83af113638b5422f9e977cebc0aaf0eaf2188eb9a8baae7f9d46c42b33a1560c.
//
// Solidity: event GovernedProductionModeEntered(address governanceSettings)
func (_WalletPayments *WalletPaymentsFilterer) ParseGovernedProductionModeEntered(log types.Log) (*WalletPaymentsGovernedProductionModeEntered, error) {
	event := new(WalletPaymentsGovernedProductionModeEntered)
	if err := _WalletPayments.contract.UnpackLog(event, "GovernedProductionModeEntered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsInstructionEmittedIterator is returned from FilterInstructionEmitted and is used to iterate over the raw logs and unpacked data for InstructionEmitted events raised by the WalletPayments contract.
type WalletPaymentsInstructionEmittedIterator struct {
	Event *WalletPaymentsInstructionEmitted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsInstructionEmittedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsInstructionEmitted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsInstructionEmitted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsInstructionEmittedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsInstructionEmittedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsInstructionEmitted represents a InstructionEmitted event raised by the WalletPayments contract.
type WalletPaymentsInstructionEmitted struct {
	WalletId         [32]byte
	AccountHash      [32]byte
	SequencePosition uint64
	Kind             uint8
	FromPaymentId    uint64
	EmittedAt        uint64
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterInstructionEmitted is a free log retrieval operation binding the contract event 0xbaae076ca88f898d3214a32ab9e879ec79a44073d8eaa6d163db0e6dc9b4c665.
//
// Solidity: event InstructionEmitted(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint8 kind, uint64 fromPaymentId, uint64 emittedAt)
func (_WalletPayments *WalletPaymentsFilterer) FilterInstructionEmitted(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsInstructionEmittedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "InstructionEmitted", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsInstructionEmittedIterator{contract: _WalletPayments.contract, event: "InstructionEmitted", logs: logs, sub: sub}, nil
}

// WatchInstructionEmitted is a free log subscription operation binding the contract event 0xbaae076ca88f898d3214a32ab9e879ec79a44073d8eaa6d163db0e6dc9b4c665.
//
// Solidity: event InstructionEmitted(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint8 kind, uint64 fromPaymentId, uint64 emittedAt)
func (_WalletPayments *WalletPaymentsFilterer) WatchInstructionEmitted(opts *bind.WatchOpts, sink chan<- *WalletPaymentsInstructionEmitted, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "InstructionEmitted", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsInstructionEmitted)
				if err := _WalletPayments.contract.UnpackLog(event, "InstructionEmitted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInstructionEmitted is a log parse operation binding the contract event 0xbaae076ca88f898d3214a32ab9e879ec79a44073d8eaa6d163db0e6dc9b4c665.
//
// Solidity: event InstructionEmitted(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint8 kind, uint64 fromPaymentId, uint64 emittedAt)
func (_WalletPayments *WalletPaymentsFilterer) ParseInstructionEmitted(log types.Log) (*WalletPaymentsInstructionEmitted, error) {
	event := new(WalletPaymentsInstructionEmitted)
	if err := _WalletPayments.contract.UnpackLog(event, "InstructionEmitted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsInstructionSettledIterator is returned from FilterInstructionSettled and is used to iterate over the raw logs and unpacked data for InstructionSettled events raised by the WalletPayments contract.
type WalletPaymentsInstructionSettledIterator struct {
	Event *WalletPaymentsInstructionSettled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsInstructionSettledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsInstructionSettled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsInstructionSettled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsInstructionSettledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsInstructionSettledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsInstructionSettled represents a InstructionSettled event raised by the WalletPayments contract.
type WalletPaymentsInstructionSettled struct {
	WalletId            [32]byte
	AccountHash         [32]byte
	SequencePosition    uint64
	Attempt             uint32
	PackageHash         [32]byte
	ChainCommitmentHash [32]byte
	Settler             common.Address
	Message             []byte
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterInstructionSettled is a free log retrieval operation binding the contract event 0xc59b6e0e12ecc84b0a369da8b09d15b169e339ec938c944a4876f86516cc245e.
//
// Solidity: event InstructionSettled(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, bytes32 packageHash, bytes32 chainCommitmentHash, address settler, bytes message)
func (_WalletPayments *WalletPaymentsFilterer) FilterInstructionSettled(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsInstructionSettledIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "InstructionSettled", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsInstructionSettledIterator{contract: _WalletPayments.contract, event: "InstructionSettled", logs: logs, sub: sub}, nil
}

// WatchInstructionSettled is a free log subscription operation binding the contract event 0xc59b6e0e12ecc84b0a369da8b09d15b169e339ec938c944a4876f86516cc245e.
//
// Solidity: event InstructionSettled(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, bytes32 packageHash, bytes32 chainCommitmentHash, address settler, bytes message)
func (_WalletPayments *WalletPaymentsFilterer) WatchInstructionSettled(opts *bind.WatchOpts, sink chan<- *WalletPaymentsInstructionSettled, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "InstructionSettled", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsInstructionSettled)
				if err := _WalletPayments.contract.UnpackLog(event, "InstructionSettled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInstructionSettled is a log parse operation binding the contract event 0xc59b6e0e12ecc84b0a369da8b09d15b169e339ec938c944a4876f86516cc245e.
//
// Solidity: event InstructionSettled(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, bytes32 packageHash, bytes32 chainCommitmentHash, address settler, bytes message)
func (_WalletPayments *WalletPaymentsFilterer) ParseInstructionSettled(log types.Log) (*WalletPaymentsInstructionSettled, error) {
	event := new(WalletPaymentsInstructionSettled)
	if err := _WalletPayments.contract.UnpackLog(event, "InstructionSettled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsNativeNonceAccountAddedIterator is returned from FilterNativeNonceAccountAdded and is used to iterate over the raw logs and unpacked data for NativeNonceAccountAdded events raised by the WalletPayments contract.
type WalletPaymentsNativeNonceAccountAddedIterator struct {
	Event *WalletPaymentsNativeNonceAccountAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsNativeNonceAccountAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsNativeNonceAccountAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsNativeNonceAccountAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsNativeNonceAccountAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsNativeNonceAccountAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsNativeNonceAccountAdded represents a NativeNonceAccountAdded event raised by the WalletPayments contract.
type WalletPaymentsNativeNonceAccountAdded struct {
	WalletRegistry       common.Address
	WalletId             [32]byte
	AccountHash          [32]byte
	SourceId             [32]byte
	AccountAddress       string
	AuthorizationAddress common.Address
	InitialNonce         uint64
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterNativeNonceAccountAdded is a free log retrieval operation binding the contract event 0xc2acce9f3db952a8b004ba0ec2bd317ee6a048dffa11dea171690cfd01f0c34e.
//
// Solidity: event NativeNonceAccountAdded(address indexed walletRegistry, bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 sourceId, string accountAddress, address authorizationAddress, uint64 initialNonce)
func (_WalletPayments *WalletPaymentsFilterer) FilterNativeNonceAccountAdded(opts *bind.FilterOpts, walletRegistry []common.Address, walletId [][32]byte, accountHash [][32]byte) (*WalletPaymentsNativeNonceAccountAddedIterator, error) {

	var walletRegistryRule []interface{}
	for _, walletRegistryItem := range walletRegistry {
		walletRegistryRule = append(walletRegistryRule, walletRegistryItem)
	}
	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "NativeNonceAccountAdded", walletRegistryRule, walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsNativeNonceAccountAddedIterator{contract: _WalletPayments.contract, event: "NativeNonceAccountAdded", logs: logs, sub: sub}, nil
}

// WatchNativeNonceAccountAdded is a free log subscription operation binding the contract event 0xc2acce9f3db952a8b004ba0ec2bd317ee6a048dffa11dea171690cfd01f0c34e.
//
// Solidity: event NativeNonceAccountAdded(address indexed walletRegistry, bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 sourceId, string accountAddress, address authorizationAddress, uint64 initialNonce)
func (_WalletPayments *WalletPaymentsFilterer) WatchNativeNonceAccountAdded(opts *bind.WatchOpts, sink chan<- *WalletPaymentsNativeNonceAccountAdded, walletRegistry []common.Address, walletId [][32]byte, accountHash [][32]byte) (event.Subscription, error) {

	var walletRegistryRule []interface{}
	for _, walletRegistryItem := range walletRegistry {
		walletRegistryRule = append(walletRegistryRule, walletRegistryItem)
	}
	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "NativeNonceAccountAdded", walletRegistryRule, walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsNativeNonceAccountAdded)
				if err := _WalletPayments.contract.UnpackLog(event, "NativeNonceAccountAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseNativeNonceAccountAdded is a log parse operation binding the contract event 0xc2acce9f3db952a8b004ba0ec2bd317ee6a048dffa11dea171690cfd01f0c34e.
//
// Solidity: event NativeNonceAccountAdded(address indexed walletRegistry, bytes32 indexed walletId, bytes32 indexed accountHash, bytes32 sourceId, string accountAddress, address authorizationAddress, uint64 initialNonce)
func (_WalletPayments *WalletPaymentsFilterer) ParseNativeNonceAccountAdded(log types.Log) (*WalletPaymentsNativeNonceAccountAdded, error) {
	event := new(WalletPaymentsNativeNonceAccountAdded)
	if err := _WalletPayments.contract.UnpackLog(event, "NativeNonceAccountAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsNativeNonceSigningRequestedIterator is returned from FilterNativeNonceSigningRequested and is used to iterate over the raw logs and unpacked data for NativeNonceSigningRequested events raised by the WalletPayments contract.
type WalletPaymentsNativeNonceSigningRequestedIterator struct {
	Event *WalletPaymentsNativeNonceSigningRequested // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsNativeNonceSigningRequestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsNativeNonceSigningRequested)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsNativeNonceSigningRequested)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsNativeNonceSigningRequestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsNativeNonceSigningRequestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsNativeNonceSigningRequested represents a NativeNonceSigningRequested event raised by the WalletPayments contract.
type WalletPaymentsNativeNonceSigningRequested struct {
	WalletId      [32]byte
	AccountHash   [32]byte
	PaymentId     uint64
	ReissueNumber uint64
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterNativeNonceSigningRequested is a free log retrieval operation binding the contract event 0xe6e8ce0d2a937d31370c0d21e5734e82042c34912fe869e6906274878883168f.
//
// Solidity: event NativeNonceSigningRequested(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed paymentId, uint64 reissueNumber)
func (_WalletPayments *WalletPaymentsFilterer) FilterNativeNonceSigningRequested(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, paymentId []uint64) (*WalletPaymentsNativeNonceSigningRequestedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var paymentIdRule []interface{}
	for _, paymentIdItem := range paymentId {
		paymentIdRule = append(paymentIdRule, paymentIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "NativeNonceSigningRequested", walletIdRule, accountHashRule, paymentIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsNativeNonceSigningRequestedIterator{contract: _WalletPayments.contract, event: "NativeNonceSigningRequested", logs: logs, sub: sub}, nil
}

// WatchNativeNonceSigningRequested is a free log subscription operation binding the contract event 0xe6e8ce0d2a937d31370c0d21e5734e82042c34912fe869e6906274878883168f.
//
// Solidity: event NativeNonceSigningRequested(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed paymentId, uint64 reissueNumber)
func (_WalletPayments *WalletPaymentsFilterer) WatchNativeNonceSigningRequested(opts *bind.WatchOpts, sink chan<- *WalletPaymentsNativeNonceSigningRequested, walletId [][32]byte, accountHash [][32]byte, paymentId []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var paymentIdRule []interface{}
	for _, paymentIdItem := range paymentId {
		paymentIdRule = append(paymentIdRule, paymentIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "NativeNonceSigningRequested", walletIdRule, accountHashRule, paymentIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsNativeNonceSigningRequested)
				if err := _WalletPayments.contract.UnpackLog(event, "NativeNonceSigningRequested", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseNativeNonceSigningRequested is a log parse operation binding the contract event 0xe6e8ce0d2a937d31370c0d21e5734e82042c34912fe869e6906274878883168f.
//
// Solidity: event NativeNonceSigningRequested(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed paymentId, uint64 reissueNumber)
func (_WalletPayments *WalletPaymentsFilterer) ParseNativeNonceSigningRequested(log types.Log) (*WalletPaymentsNativeNonceSigningRequested, error) {
	event := new(WalletPaymentsNativeNonceSigningRequested)
	if err := _WalletPayments.contract.UnpackLog(event, "NativeNonceSigningRequested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsOpenAttemptAbandonedIterator is returned from FilterOpenAttemptAbandoned and is used to iterate over the raw logs and unpacked data for OpenAttemptAbandoned events raised by the WalletPayments contract.
type WalletPaymentsOpenAttemptAbandonedIterator struct {
	Event *WalletPaymentsOpenAttemptAbandoned // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsOpenAttemptAbandonedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsOpenAttemptAbandoned)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsOpenAttemptAbandoned)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsOpenAttemptAbandonedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsOpenAttemptAbandonedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsOpenAttemptAbandoned represents a OpenAttemptAbandoned event raised by the WalletPayments contract.
type WalletPaymentsOpenAttemptAbandoned struct {
	WalletId         [32]byte
	AccountHash      [32]byte
	SequencePosition uint64
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterOpenAttemptAbandoned is a free log retrieval operation binding the contract event 0xa7365c9c1b635d05726dfdb38e77a43a89ba5f597af7c50c40d081abcd7e1e9c.
//
// Solidity: event OpenAttemptAbandoned(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition)
func (_WalletPayments *WalletPaymentsFilterer) FilterOpenAttemptAbandoned(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsOpenAttemptAbandonedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "OpenAttemptAbandoned", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsOpenAttemptAbandonedIterator{contract: _WalletPayments.contract, event: "OpenAttemptAbandoned", logs: logs, sub: sub}, nil
}

// WatchOpenAttemptAbandoned is a free log subscription operation binding the contract event 0xa7365c9c1b635d05726dfdb38e77a43a89ba5f597af7c50c40d081abcd7e1e9c.
//
// Solidity: event OpenAttemptAbandoned(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition)
func (_WalletPayments *WalletPaymentsFilterer) WatchOpenAttemptAbandoned(opts *bind.WatchOpts, sink chan<- *WalletPaymentsOpenAttemptAbandoned, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "OpenAttemptAbandoned", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsOpenAttemptAbandoned)
				if err := _WalletPayments.contract.UnpackLog(event, "OpenAttemptAbandoned", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOpenAttemptAbandoned is a log parse operation binding the contract event 0xa7365c9c1b635d05726dfdb38e77a43a89ba5f597af7c50c40d081abcd7e1e9c.
//
// Solidity: event OpenAttemptAbandoned(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition)
func (_WalletPayments *WalletPaymentsFilterer) ParseOpenAttemptAbandoned(log types.Log) (*WalletPaymentsOpenAttemptAbandoned, error) {
	event := new(WalletPaymentsOpenAttemptAbandoned)
	if err := _WalletPayments.contract.UnpackLog(event, "OpenAttemptAbandoned", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsOperationNullifiedIterator is returned from FilterOperationNullified and is used to iterate over the raw logs and unpacked data for OperationNullified events raised by the WalletPayments contract.
type WalletPaymentsOperationNullifiedIterator struct {
	Event *WalletPaymentsOperationNullified // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsOperationNullifiedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsOperationNullified)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsOperationNullified)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsOperationNullifiedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsOperationNullifiedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsOperationNullified represents a OperationNullified event raised by the WalletPayments contract.
type WalletPaymentsOperationNullified struct {
	WalletId         [32]byte
	AccountHash      [32]byte
	SequencePosition uint64
	Attempt          uint32
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterOperationNullified is a free log retrieval operation binding the contract event 0x0e96509789b437ee6ab21422721684b53ee357091c05f75b639afd2e37682ebe.
//
// Solidity: event OperationNullified(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt)
func (_WalletPayments *WalletPaymentsFilterer) FilterOperationNullified(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsOperationNullifiedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "OperationNullified", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsOperationNullifiedIterator{contract: _WalletPayments.contract, event: "OperationNullified", logs: logs, sub: sub}, nil
}

// WatchOperationNullified is a free log subscription operation binding the contract event 0x0e96509789b437ee6ab21422721684b53ee357091c05f75b639afd2e37682ebe.
//
// Solidity: event OperationNullified(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt)
func (_WalletPayments *WalletPaymentsFilterer) WatchOperationNullified(opts *bind.WatchOpts, sink chan<- *WalletPaymentsOperationNullified, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "OperationNullified", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsOperationNullified)
				if err := _WalletPayments.contract.UnpackLog(event, "OperationNullified", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOperationNullified is a log parse operation binding the contract event 0x0e96509789b437ee6ab21422721684b53ee357091c05f75b639afd2e37682ebe.
//
// Solidity: event OperationNullified(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt)
func (_WalletPayments *WalletPaymentsFilterer) ParseOperationNullified(log types.Log) (*WalletPaymentsOperationNullified, error) {
	event := new(WalletPaymentsOperationNullified)
	if err := _WalletPayments.contract.UnpackLog(event, "OperationNullified", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsPaymentQueuedIterator is returned from FilterPaymentQueued and is used to iterate over the raw logs and unpacked data for PaymentQueued events raised by the WalletPayments contract.
type WalletPaymentsPaymentQueuedIterator struct {
	Event *WalletPaymentsPaymentQueued // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsPaymentQueuedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsPaymentQueued)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsPaymentQueued)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsPaymentQueuedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsPaymentQueuedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsPaymentQueued represents a PaymentQueued event raised by the WalletPayments contract.
type WalletPaymentsPaymentQueued struct {
	WalletId         [32]byte
	AccountHash      [32]byte
	PaymentId        uint64
	RecipientAddress string
	TokenId          []byte
	Amount           *big.Int
	PaymentReference [32]byte
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterPaymentQueued is a free log retrieval operation binding the contract event 0x5f0c0d5059b68b926129a668dfbd698c79186980d3d53962dbfbbf0de491ade4.
//
// Solidity: event PaymentQueued(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed paymentId, string recipientAddress, bytes tokenId, uint128 amount, bytes32 paymentReference)
func (_WalletPayments *WalletPaymentsFilterer) FilterPaymentQueued(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, paymentId []uint64) (*WalletPaymentsPaymentQueuedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var paymentIdRule []interface{}
	for _, paymentIdItem := range paymentId {
		paymentIdRule = append(paymentIdRule, paymentIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "PaymentQueued", walletIdRule, accountHashRule, paymentIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsPaymentQueuedIterator{contract: _WalletPayments.contract, event: "PaymentQueued", logs: logs, sub: sub}, nil
}

// WatchPaymentQueued is a free log subscription operation binding the contract event 0x5f0c0d5059b68b926129a668dfbd698c79186980d3d53962dbfbbf0de491ade4.
//
// Solidity: event PaymentQueued(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed paymentId, string recipientAddress, bytes tokenId, uint128 amount, bytes32 paymentReference)
func (_WalletPayments *WalletPaymentsFilterer) WatchPaymentQueued(opts *bind.WatchOpts, sink chan<- *WalletPaymentsPaymentQueued, walletId [][32]byte, accountHash [][32]byte, paymentId []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var paymentIdRule []interface{}
	for _, paymentIdItem := range paymentId {
		paymentIdRule = append(paymentIdRule, paymentIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "PaymentQueued", walletIdRule, accountHashRule, paymentIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsPaymentQueued)
				if err := _WalletPayments.contract.UnpackLog(event, "PaymentQueued", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePaymentQueued is a log parse operation binding the contract event 0x5f0c0d5059b68b926129a668dfbd698c79186980d3d53962dbfbbf0de491ade4.
//
// Solidity: event PaymentQueued(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed paymentId, string recipientAddress, bytes tokenId, uint128 amount, bytes32 paymentReference)
func (_WalletPayments *WalletPaymentsFilterer) ParsePaymentQueued(log types.Log) (*WalletPaymentsPaymentQueued, error) {
	event := new(WalletPaymentsPaymentQueued)
	if err := _WalletPayments.contract.UnpackLog(event, "PaymentQueued", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsProjectBtcWalletParamsSetIterator is returned from FilterProjectBtcWalletParamsSet and is used to iterate over the raw logs and unpacked data for ProjectBtcWalletParamsSet events raised by the WalletPayments contract.
type WalletPaymentsProjectBtcWalletParamsSetIterator struct {
	Event *WalletPaymentsProjectBtcWalletParamsSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsProjectBtcWalletParamsSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsProjectBtcWalletParamsSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsProjectBtcWalletParamsSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsProjectBtcWalletParamsSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsProjectBtcWalletParamsSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsProjectBtcWalletParamsSet represents a ProjectBtcWalletParamsSet event raised by the WalletPayments contract.
type WalletPaymentsProjectBtcWalletParamsSet struct {
	ProjectId [32]byte
	Params    IBtcParamsBtcWalletParams
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterProjectBtcWalletParamsSet is a free log retrieval operation binding the contract event 0x53266135bc48976313f86204a90ed0645b7741b7fb568d638683d80143513254.
//
// Solidity: event ProjectBtcWalletParamsSet(bytes32 indexed projectId, (uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) params)
func (_WalletPayments *WalletPaymentsFilterer) FilterProjectBtcWalletParamsSet(opts *bind.FilterOpts, projectId [][32]byte) (*WalletPaymentsProjectBtcWalletParamsSetIterator, error) {

	var projectIdRule []interface{}
	for _, projectIdItem := range projectId {
		projectIdRule = append(projectIdRule, projectIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "ProjectBtcWalletParamsSet", projectIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsProjectBtcWalletParamsSetIterator{contract: _WalletPayments.contract, event: "ProjectBtcWalletParamsSet", logs: logs, sub: sub}, nil
}

// WatchProjectBtcWalletParamsSet is a free log subscription operation binding the contract event 0x53266135bc48976313f86204a90ed0645b7741b7fb568d638683d80143513254.
//
// Solidity: event ProjectBtcWalletParamsSet(bytes32 indexed projectId, (uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) params)
func (_WalletPayments *WalletPaymentsFilterer) WatchProjectBtcWalletParamsSet(opts *bind.WatchOpts, sink chan<- *WalletPaymentsProjectBtcWalletParamsSet, projectId [][32]byte) (event.Subscription, error) {

	var projectIdRule []interface{}
	for _, projectIdItem := range projectId {
		projectIdRule = append(projectIdRule, projectIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "ProjectBtcWalletParamsSet", projectIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsProjectBtcWalletParamsSet)
				if err := _WalletPayments.contract.UnpackLog(event, "ProjectBtcWalletParamsSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProjectBtcWalletParamsSet is a log parse operation binding the contract event 0x53266135bc48976313f86204a90ed0645b7741b7fb568d638683d80143513254.
//
// Solidity: event ProjectBtcWalletParamsSet(bytes32 indexed projectId, (uint16,uint8,uint8,uint8,uint8,uint8,uint8,uint32) params)
func (_WalletPayments *WalletPaymentsFilterer) ParseProjectBtcWalletParamsSet(log types.Log) (*WalletPaymentsProjectBtcWalletParamsSet, error) {
	event := new(WalletPaymentsProjectBtcWalletParamsSet)
	if err := _WalletPayments.contract.UnpackLog(event, "ProjectBtcWalletParamsSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsProjectFeeScheduleClearedIterator is returned from FilterProjectFeeScheduleCleared and is used to iterate over the raw logs and unpacked data for ProjectFeeScheduleCleared events raised by the WalletPayments contract.
type WalletPaymentsProjectFeeScheduleClearedIterator struct {
	Event *WalletPaymentsProjectFeeScheduleCleared // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsProjectFeeScheduleClearedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsProjectFeeScheduleCleared)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsProjectFeeScheduleCleared)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsProjectFeeScheduleClearedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsProjectFeeScheduleClearedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsProjectFeeScheduleCleared represents a ProjectFeeScheduleCleared event raised by the WalletPayments contract.
type WalletPaymentsProjectFeeScheduleCleared struct {
	ProjectId [32]byte
	SourceId  [32]byte
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterProjectFeeScheduleCleared is a free log retrieval operation binding the contract event 0xe3f22e2cb60f792203c33a8b3ce8faae7df971c5bd56aa1beca573c904909aa2.
//
// Solidity: event ProjectFeeScheduleCleared(bytes32 indexed projectId, bytes32 indexed sourceId)
func (_WalletPayments *WalletPaymentsFilterer) FilterProjectFeeScheduleCleared(opts *bind.FilterOpts, projectId [][32]byte, sourceId [][32]byte) (*WalletPaymentsProjectFeeScheduleClearedIterator, error) {

	var projectIdRule []interface{}
	for _, projectIdItem := range projectId {
		projectIdRule = append(projectIdRule, projectIdItem)
	}
	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "ProjectFeeScheduleCleared", projectIdRule, sourceIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsProjectFeeScheduleClearedIterator{contract: _WalletPayments.contract, event: "ProjectFeeScheduleCleared", logs: logs, sub: sub}, nil
}

// WatchProjectFeeScheduleCleared is a free log subscription operation binding the contract event 0xe3f22e2cb60f792203c33a8b3ce8faae7df971c5bd56aa1beca573c904909aa2.
//
// Solidity: event ProjectFeeScheduleCleared(bytes32 indexed projectId, bytes32 indexed sourceId)
func (_WalletPayments *WalletPaymentsFilterer) WatchProjectFeeScheduleCleared(opts *bind.WatchOpts, sink chan<- *WalletPaymentsProjectFeeScheduleCleared, projectId [][32]byte, sourceId [][32]byte) (event.Subscription, error) {

	var projectIdRule []interface{}
	for _, projectIdItem := range projectId {
		projectIdRule = append(projectIdRule, projectIdItem)
	}
	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "ProjectFeeScheduleCleared", projectIdRule, sourceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsProjectFeeScheduleCleared)
				if err := _WalletPayments.contract.UnpackLog(event, "ProjectFeeScheduleCleared", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProjectFeeScheduleCleared is a log parse operation binding the contract event 0xe3f22e2cb60f792203c33a8b3ce8faae7df971c5bd56aa1beca573c904909aa2.
//
// Solidity: event ProjectFeeScheduleCleared(bytes32 indexed projectId, bytes32 indexed sourceId)
func (_WalletPayments *WalletPaymentsFilterer) ParseProjectFeeScheduleCleared(log types.Log) (*WalletPaymentsProjectFeeScheduleCleared, error) {
	event := new(WalletPaymentsProjectFeeScheduleCleared)
	if err := _WalletPayments.contract.UnpackLog(event, "ProjectFeeScheduleCleared", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsProjectFeeScheduleSetIterator is returned from FilterProjectFeeScheduleSet and is used to iterate over the raw logs and unpacked data for ProjectFeeScheduleSet events raised by the WalletPayments contract.
type WalletPaymentsProjectFeeScheduleSetIterator struct {
	Event *WalletPaymentsProjectFeeScheduleSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsProjectFeeScheduleSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsProjectFeeScheduleSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsProjectFeeScheduleSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsProjectFeeScheduleSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsProjectFeeScheduleSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsProjectFeeScheduleSet represents a ProjectFeeScheduleSet event raised by the WalletPayments contract.
type WalletPaymentsProjectFeeScheduleSet struct {
	ProjectId   [32]byte
	SourceId    [32]byte
	FeeSchedule []FeeScheduleEntry
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterProjectFeeScheduleSet is a free log retrieval operation binding the contract event 0xbf2c68fcd2f4ce03009cd21ea065e36803d64647a5840a1b97cdf4bdfc1dacfe.
//
// Solidity: event ProjectFeeScheduleSet(bytes32 indexed projectId, bytes32 indexed sourceId, (int16,uint16)[] feeSchedule)
func (_WalletPayments *WalletPaymentsFilterer) FilterProjectFeeScheduleSet(opts *bind.FilterOpts, projectId [][32]byte, sourceId [][32]byte) (*WalletPaymentsProjectFeeScheduleSetIterator, error) {

	var projectIdRule []interface{}
	for _, projectIdItem := range projectId {
		projectIdRule = append(projectIdRule, projectIdItem)
	}
	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "ProjectFeeScheduleSet", projectIdRule, sourceIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsProjectFeeScheduleSetIterator{contract: _WalletPayments.contract, event: "ProjectFeeScheduleSet", logs: logs, sub: sub}, nil
}

// WatchProjectFeeScheduleSet is a free log subscription operation binding the contract event 0xbf2c68fcd2f4ce03009cd21ea065e36803d64647a5840a1b97cdf4bdfc1dacfe.
//
// Solidity: event ProjectFeeScheduleSet(bytes32 indexed projectId, bytes32 indexed sourceId, (int16,uint16)[] feeSchedule)
func (_WalletPayments *WalletPaymentsFilterer) WatchProjectFeeScheduleSet(opts *bind.WatchOpts, sink chan<- *WalletPaymentsProjectFeeScheduleSet, projectId [][32]byte, sourceId [][32]byte) (event.Subscription, error) {

	var projectIdRule []interface{}
	for _, projectIdItem := range projectId {
		projectIdRule = append(projectIdRule, projectIdItem)
	}
	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "ProjectFeeScheduleSet", projectIdRule, sourceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsProjectFeeScheduleSet)
				if err := _WalletPayments.contract.UnpackLog(event, "ProjectFeeScheduleSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProjectFeeScheduleSet is a log parse operation binding the contract event 0xbf2c68fcd2f4ce03009cd21ea065e36803d64647a5840a1b97cdf4bdfc1dacfe.
//
// Solidity: event ProjectFeeScheduleSet(bytes32 indexed projectId, bytes32 indexed sourceId, (int16,uint16)[] feeSchedule)
func (_WalletPayments *WalletPaymentsFilterer) ParseProjectFeeScheduleSet(log types.Log) (*WalletPaymentsProjectFeeScheduleSet, error) {
	event := new(WalletPaymentsProjectFeeScheduleSet)
	if err := _WalletPayments.contract.UnpackLog(event, "ProjectFeeScheduleSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsProjectProposersSetIterator is returned from FilterProjectProposersSet and is used to iterate over the raw logs and unpacked data for ProjectProposersSet events raised by the WalletPayments contract.
type WalletPaymentsProjectProposersSetIterator struct {
	Event *WalletPaymentsProjectProposersSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsProjectProposersSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsProjectProposersSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsProjectProposersSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsProjectProposersSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsProjectProposersSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsProjectProposersSet represents a ProjectProposersSet event raised by the WalletPayments contract.
type WalletPaymentsProjectProposersSet struct {
	ProjectId [32]byte
	Proposers []common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterProjectProposersSet is a free log retrieval operation binding the contract event 0x1027e8086fa8808793e837def6796fbf017796c26fdd96dadf5790efe171d3f5.
//
// Solidity: event ProjectProposersSet(bytes32 indexed projectId, address[] proposers)
func (_WalletPayments *WalletPaymentsFilterer) FilterProjectProposersSet(opts *bind.FilterOpts, projectId [][32]byte) (*WalletPaymentsProjectProposersSetIterator, error) {

	var projectIdRule []interface{}
	for _, projectIdItem := range projectId {
		projectIdRule = append(projectIdRule, projectIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "ProjectProposersSet", projectIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsProjectProposersSetIterator{contract: _WalletPayments.contract, event: "ProjectProposersSet", logs: logs, sub: sub}, nil
}

// WatchProjectProposersSet is a free log subscription operation binding the contract event 0x1027e8086fa8808793e837def6796fbf017796c26fdd96dadf5790efe171d3f5.
//
// Solidity: event ProjectProposersSet(bytes32 indexed projectId, address[] proposers)
func (_WalletPayments *WalletPaymentsFilterer) WatchProjectProposersSet(opts *bind.WatchOpts, sink chan<- *WalletPaymentsProjectProposersSet, projectId [][32]byte) (event.Subscription, error) {

	var projectIdRule []interface{}
	for _, projectIdItem := range projectId {
		projectIdRule = append(projectIdRule, projectIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "ProjectProposersSet", projectIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsProjectProposersSet)
				if err := _WalletPayments.contract.UnpackLog(event, "ProjectProposersSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProjectProposersSet is a log parse operation binding the contract event 0x1027e8086fa8808793e837def6796fbf017796c26fdd96dadf5790efe171d3f5.
//
// Solidity: event ProjectProposersSet(bytes32 indexed projectId, address[] proposers)
func (_WalletPayments *WalletPaymentsFilterer) ParseProjectProposersSet(log types.Log) (*WalletPaymentsProjectProposersSet, error) {
	event := new(WalletPaymentsProjectProposersSet)
	if err := _WalletPayments.contract.UnpackLog(event, "ProjectProposersSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsProposalContendedIterator is returned from FilterProposalContended and is used to iterate over the raw logs and unpacked data for ProposalContended events raised by the WalletPayments contract.
type WalletPaymentsProposalContendedIterator struct {
	Event *WalletPaymentsProposalContended // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsProposalContendedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsProposalContended)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsProposalContended)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsProposalContendedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsProposalContendedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsProposalContended represents a ProposalContended event raised by the WalletPayments contract.
type WalletPaymentsProposalContended struct {
	WalletId           [32]byte
	AccountHash        [32]byte
	SequencePosition   uint64
	Attempt            uint32
	PackageHash        [32]byte
	EnvelopeHash       [32]byte
	Proposer           common.Address
	Score              *big.Int
	RequestBlockNumber uint64
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterProposalContended is a free log retrieval operation binding the contract event 0xbdf5fa4a999f714eaef9dfa1cf7b38a1baa579186742d0a2bf444b7e86517f2f.
//
// Solidity: event ProposalContended(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, bytes32 packageHash, bytes32 envelopeHash, address proposer, uint256 score, uint64 requestBlockNumber)
func (_WalletPayments *WalletPaymentsFilterer) FilterProposalContended(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsProposalContendedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "ProposalContended", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsProposalContendedIterator{contract: _WalletPayments.contract, event: "ProposalContended", logs: logs, sub: sub}, nil
}

// WatchProposalContended is a free log subscription operation binding the contract event 0xbdf5fa4a999f714eaef9dfa1cf7b38a1baa579186742d0a2bf444b7e86517f2f.
//
// Solidity: event ProposalContended(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, bytes32 packageHash, bytes32 envelopeHash, address proposer, uint256 score, uint64 requestBlockNumber)
func (_WalletPayments *WalletPaymentsFilterer) WatchProposalContended(opts *bind.WatchOpts, sink chan<- *WalletPaymentsProposalContended, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "ProposalContended", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsProposalContended)
				if err := _WalletPayments.contract.UnpackLog(event, "ProposalContended", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProposalContended is a log parse operation binding the contract event 0xbdf5fa4a999f714eaef9dfa1cf7b38a1baa579186742d0a2bf444b7e86517f2f.
//
// Solidity: event ProposalContended(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, bytes32 packageHash, bytes32 envelopeHash, address proposer, uint256 score, uint64 requestBlockNumber)
func (_WalletPayments *WalletPaymentsFilterer) ParseProposalContended(log types.Log) (*WalletPaymentsProposalContended, error) {
	event := new(WalletPaymentsProposalContended)
	if err := _WalletPayments.contract.UnpackLog(event, "ProposalContended", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsProposalLeadingIterator is returned from FilterProposalLeading and is used to iterate over the raw logs and unpacked data for ProposalLeading events raised by the WalletPayments contract.
type WalletPaymentsProposalLeadingIterator struct {
	Event *WalletPaymentsProposalLeading // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsProposalLeadingIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsProposalLeading)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsProposalLeading)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsProposalLeadingIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsProposalLeadingIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsProposalLeading represents a ProposalLeading event raised by the WalletPayments contract.
type WalletPaymentsProposalLeading struct {
	WalletId           [32]byte
	AccountHash        [32]byte
	SequencePosition   uint64
	Attempt            uint32
	PackageHash        [32]byte
	EnvelopeHash       [32]byte
	Proposer           common.Address
	Score              *big.Int
	RequestBlockNumber uint64
	GraceEndsAt        uint64
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterProposalLeading is a free log retrieval operation binding the contract event 0x2a4c46fab4425c28db0fd051d07dc85cd29154f61fe79c0be41d9f2c09c71e7a.
//
// Solidity: event ProposalLeading(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, bytes32 packageHash, bytes32 envelopeHash, address proposer, uint256 score, uint64 requestBlockNumber, uint64 graceEndsAt)
func (_WalletPayments *WalletPaymentsFilterer) FilterProposalLeading(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsProposalLeadingIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "ProposalLeading", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsProposalLeadingIterator{contract: _WalletPayments.contract, event: "ProposalLeading", logs: logs, sub: sub}, nil
}

// WatchProposalLeading is a free log subscription operation binding the contract event 0x2a4c46fab4425c28db0fd051d07dc85cd29154f61fe79c0be41d9f2c09c71e7a.
//
// Solidity: event ProposalLeading(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, bytes32 packageHash, bytes32 envelopeHash, address proposer, uint256 score, uint64 requestBlockNumber, uint64 graceEndsAt)
func (_WalletPayments *WalletPaymentsFilterer) WatchProposalLeading(opts *bind.WatchOpts, sink chan<- *WalletPaymentsProposalLeading, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "ProposalLeading", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsProposalLeading)
				if err := _WalletPayments.contract.UnpackLog(event, "ProposalLeading", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProposalLeading is a log parse operation binding the contract event 0x2a4c46fab4425c28db0fd051d07dc85cd29154f61fe79c0be41d9f2c09c71e7a.
//
// Solidity: event ProposalLeading(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, bytes32 packageHash, bytes32 envelopeHash, address proposer, uint256 score, uint64 requestBlockNumber, uint64 graceEndsAt)
func (_WalletPayments *WalletPaymentsFilterer) ParseProposalLeading(log types.Log) (*WalletPaymentsProposalLeading, error) {
	event := new(WalletPaymentsProposalLeading)
	if err := _WalletPayments.contract.UnpackLog(event, "ProposalLeading", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsProposerUrlSetIterator is returned from FilterProposerUrlSet and is used to iterate over the raw logs and unpacked data for ProposerUrlSet events raised by the WalletPayments contract.
type WalletPaymentsProposerUrlSetIterator struct {
	Event *WalletPaymentsProposerUrlSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsProposerUrlSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsProposerUrlSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsProposerUrlSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsProposerUrlSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsProposerUrlSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsProposerUrlSet represents a ProposerUrlSet event raised by the WalletPayments contract.
type WalletPaymentsProposerUrlSet struct {
	Proposer common.Address
	Url      string
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterProposerUrlSet is a free log retrieval operation binding the contract event 0xee095b0a35b4b51332b007a1aad7a32e468c7db3c59888b420e208dcfbf11054.
//
// Solidity: event ProposerUrlSet(address indexed proposer, string url)
func (_WalletPayments *WalletPaymentsFilterer) FilterProposerUrlSet(opts *bind.FilterOpts, proposer []common.Address) (*WalletPaymentsProposerUrlSetIterator, error) {

	var proposerRule []interface{}
	for _, proposerItem := range proposer {
		proposerRule = append(proposerRule, proposerItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "ProposerUrlSet", proposerRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsProposerUrlSetIterator{contract: _WalletPayments.contract, event: "ProposerUrlSet", logs: logs, sub: sub}, nil
}

// WatchProposerUrlSet is a free log subscription operation binding the contract event 0xee095b0a35b4b51332b007a1aad7a32e468c7db3c59888b420e208dcfbf11054.
//
// Solidity: event ProposerUrlSet(address indexed proposer, string url)
func (_WalletPayments *WalletPaymentsFilterer) WatchProposerUrlSet(opts *bind.WatchOpts, sink chan<- *WalletPaymentsProposerUrlSet, proposer []common.Address) (event.Subscription, error) {

	var proposerRule []interface{}
	for _, proposerItem := range proposer {
		proposerRule = append(proposerRule, proposerItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "ProposerUrlSet", proposerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsProposerUrlSet)
				if err := _WalletPayments.contract.UnpackLog(event, "ProposerUrlSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProposerUrlSet is a log parse operation binding the contract event 0xee095b0a35b4b51332b007a1aad7a32e468c7db3c59888b420e208dcfbf11054.
//
// Solidity: event ProposerUrlSet(address indexed proposer, string url)
func (_WalletPayments *WalletPaymentsFilterer) ParseProposerUrlSet(log types.Log) (*WalletPaymentsProposerUrlSet, error) {
	event := new(WalletPaymentsProposerUrlSet)
	if err := _WalletPayments.contract.UnpackLog(event, "ProposerUrlSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsQueuedPaymentsNullifiedIterator is returned from FilterQueuedPaymentsNullified and is used to iterate over the raw logs and unpacked data for QueuedPaymentsNullified events raised by the WalletPayments contract.
type WalletPaymentsQueuedPaymentsNullifiedIterator struct {
	Event *WalletPaymentsQueuedPaymentsNullified // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsQueuedPaymentsNullifiedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsQueuedPaymentsNullified)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsQueuedPaymentsNullified)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsQueuedPaymentsNullifiedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsQueuedPaymentsNullifiedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsQueuedPaymentsNullified represents a QueuedPaymentsNullified event raised by the WalletPayments contract.
type WalletPaymentsQueuedPaymentsNullified struct {
	WalletId         [32]byte
	AccountHash      [32]byte
	SequencePosition uint64
	PaymentIds       []uint64
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterQueuedPaymentsNullified is a free log retrieval operation binding the contract event 0x04f635b6281e326cdefa2e780a774cad361c64f3b8686f3680f9b9bad393f718.
//
// Solidity: event QueuedPaymentsNullified(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint64[] paymentIds)
func (_WalletPayments *WalletPaymentsFilterer) FilterQueuedPaymentsNullified(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsQueuedPaymentsNullifiedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "QueuedPaymentsNullified", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsQueuedPaymentsNullifiedIterator{contract: _WalletPayments.contract, event: "QueuedPaymentsNullified", logs: logs, sub: sub}, nil
}

// WatchQueuedPaymentsNullified is a free log subscription operation binding the contract event 0x04f635b6281e326cdefa2e780a774cad361c64f3b8686f3680f9b9bad393f718.
//
// Solidity: event QueuedPaymentsNullified(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint64[] paymentIds)
func (_WalletPayments *WalletPaymentsFilterer) WatchQueuedPaymentsNullified(opts *bind.WatchOpts, sink chan<- *WalletPaymentsQueuedPaymentsNullified, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "QueuedPaymentsNullified", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsQueuedPaymentsNullified)
				if err := _WalletPayments.contract.UnpackLog(event, "QueuedPaymentsNullified", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseQueuedPaymentsNullified is a log parse operation binding the contract event 0x04f635b6281e326cdefa2e780a774cad361c64f3b8686f3680f9b9bad393f718.
//
// Solidity: event QueuedPaymentsNullified(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint64[] paymentIds)
func (_WalletPayments *WalletPaymentsFilterer) ParseQueuedPaymentsNullified(log types.Log) (*WalletPaymentsQueuedPaymentsNullified, error) {
	event := new(WalletPaymentsQueuedPaymentsNullified)
	if err := _WalletPayments.contract.UnpackLog(event, "QueuedPaymentsNullified", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsReissueEmittedIterator is returned from FilterReissueEmitted and is used to iterate over the raw logs and unpacked data for ReissueEmitted events raised by the WalletPayments contract.
type WalletPaymentsReissueEmittedIterator struct {
	Event *WalletPaymentsReissueEmitted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsReissueEmittedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsReissueEmitted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsReissueEmitted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsReissueEmittedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsReissueEmittedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsReissueEmitted represents a ReissueEmitted event raised by the WalletPayments contract.
type WalletPaymentsReissueEmitted struct {
	WalletId            [32]byte
	AccountHash         [32]byte
	SequencePosition    uint64
	Attempt             uint32
	NullifiedPaymentIds []uint64
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterReissueEmitted is a free log retrieval operation binding the contract event 0xd6f6806b8ba7f0359aa8b7623eb8647532070bf5d8620d5d57b04a50a5140f3e.
//
// Solidity: event ReissueEmitted(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint64[] nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsFilterer) FilterReissueEmitted(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsReissueEmittedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "ReissueEmitted", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsReissueEmittedIterator{contract: _WalletPayments.contract, event: "ReissueEmitted", logs: logs, sub: sub}, nil
}

// WatchReissueEmitted is a free log subscription operation binding the contract event 0xd6f6806b8ba7f0359aa8b7623eb8647532070bf5d8620d5d57b04a50a5140f3e.
//
// Solidity: event ReissueEmitted(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint64[] nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsFilterer) WatchReissueEmitted(opts *bind.WatchOpts, sink chan<- *WalletPaymentsReissueEmitted, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "ReissueEmitted", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsReissueEmitted)
				if err := _WalletPayments.contract.UnpackLog(event, "ReissueEmitted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseReissueEmitted is a log parse operation binding the contract event 0xd6f6806b8ba7f0359aa8b7623eb8647532070bf5d8620d5d57b04a50a5140f3e.
//
// Solidity: event ReissueEmitted(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, uint64[] nullifiedPaymentIds)
func (_WalletPayments *WalletPaymentsFilterer) ParseReissueEmitted(log types.Log) (*WalletPaymentsReissueEmitted, error) {
	event := new(WalletPaymentsReissueEmitted)
	if err := _WalletPayments.contract.UnpackLog(event, "ReissueEmitted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsSequenceConfirmedIterator is returned from FilterSequenceConfirmed and is used to iterate over the raw logs and unpacked data for SequenceConfirmed events raised by the WalletPayments contract.
type WalletPaymentsSequenceConfirmedIterator struct {
	Event *WalletPaymentsSequenceConfirmed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsSequenceConfirmedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsSequenceConfirmed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsSequenceConfirmed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsSequenceConfirmedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsSequenceConfirmedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsSequenceConfirmed represents a SequenceConfirmed event raised by the WalletPayments contract.
type WalletPaymentsSequenceConfirmed struct {
	WalletId              [32]byte
	AccountHash           [32]byte
	FirstSequencePosition uint64
	LastSequencePosition  uint64
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterSequenceConfirmed is a free log retrieval operation binding the contract event 0x7095470cd48cdd17880bd97796cb23ac0272afaa59d9dfa3776a9484743082b1.
//
// Solidity: event SequenceConfirmed(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 firstSequencePosition, uint64 lastSequencePosition)
func (_WalletPayments *WalletPaymentsFilterer) FilterSequenceConfirmed(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte) (*WalletPaymentsSequenceConfirmedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "SequenceConfirmed", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsSequenceConfirmedIterator{contract: _WalletPayments.contract, event: "SequenceConfirmed", logs: logs, sub: sub}, nil
}

// WatchSequenceConfirmed is a free log subscription operation binding the contract event 0x7095470cd48cdd17880bd97796cb23ac0272afaa59d9dfa3776a9484743082b1.
//
// Solidity: event SequenceConfirmed(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 firstSequencePosition, uint64 lastSequencePosition)
func (_WalletPayments *WalletPaymentsFilterer) WatchSequenceConfirmed(opts *bind.WatchOpts, sink chan<- *WalletPaymentsSequenceConfirmed, walletId [][32]byte, accountHash [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "SequenceConfirmed", walletIdRule, accountHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsSequenceConfirmed)
				if err := _WalletPayments.contract.UnpackLog(event, "SequenceConfirmed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSequenceConfirmed is a log parse operation binding the contract event 0x7095470cd48cdd17880bd97796cb23ac0272afaa59d9dfa3776a9484743082b1.
//
// Solidity: event SequenceConfirmed(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 firstSequencePosition, uint64 lastSequencePosition)
func (_WalletPayments *WalletPaymentsFilterer) ParseSequenceConfirmed(log types.Log) (*WalletPaymentsSequenceConfirmed, error) {
	event := new(WalletPaymentsSequenceConfirmed)
	if err := _WalletPayments.contract.UnpackLog(event, "SequenceConfirmed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsSigningRequestedIterator is returned from FilterSigningRequested and is used to iterate over the raw logs and unpacked data for SigningRequested events raised by the WalletPayments contract.
type WalletPaymentsSigningRequestedIterator struct {
	Event *WalletPaymentsSigningRequested // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsSigningRequestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsSigningRequested)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsSigningRequested)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsSigningRequestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsSigningRequestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsSigningRequested represents a SigningRequested event raised by the WalletPayments contract.
type WalletPaymentsSigningRequested struct {
	WalletId            [32]byte
	AccountHash         [32]byte
	SequencePosition    uint64
	Attempt             uint32
	PackageHash         [32]byte
	ChainCommitmentHash [32]byte
	InstructionId       [32]byte
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterSigningRequested is a free log retrieval operation binding the contract event 0x71055f0256ea5710ce7af151ba7da5626dca9774b90933d1b1da8778e8d2e318.
//
// Solidity: event SigningRequested(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, bytes32 packageHash, bytes32 chainCommitmentHash, bytes32 instructionId)
func (_WalletPayments *WalletPaymentsFilterer) FilterSigningRequested(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (*WalletPaymentsSigningRequestedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "SigningRequested", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsSigningRequestedIterator{contract: _WalletPayments.contract, event: "SigningRequested", logs: logs, sub: sub}, nil
}

// WatchSigningRequested is a free log subscription operation binding the contract event 0x71055f0256ea5710ce7af151ba7da5626dca9774b90933d1b1da8778e8d2e318.
//
// Solidity: event SigningRequested(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, bytes32 packageHash, bytes32 chainCommitmentHash, bytes32 instructionId)
func (_WalletPayments *WalletPaymentsFilterer) WatchSigningRequested(opts *bind.WatchOpts, sink chan<- *WalletPaymentsSigningRequested, walletId [][32]byte, accountHash [][32]byte, sequencePosition []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var sequencePositionRule []interface{}
	for _, sequencePositionItem := range sequencePosition {
		sequencePositionRule = append(sequencePositionRule, sequencePositionItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "SigningRequested", walletIdRule, accountHashRule, sequencePositionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsSigningRequested)
				if err := _WalletPayments.contract.UnpackLog(event, "SigningRequested", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSigningRequested is a log parse operation binding the contract event 0x71055f0256ea5710ce7af151ba7da5626dca9774b90933d1b1da8778e8d2e318.
//
// Solidity: event SigningRequested(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed sequencePosition, uint32 attempt, bytes32 packageHash, bytes32 chainCommitmentHash, bytes32 instructionId)
func (_WalletPayments *WalletPaymentsFilterer) ParseSigningRequested(log types.Log) (*WalletPaymentsSigningRequested, error) {
	event := new(WalletPaymentsSigningRequested)
	if err := _WalletPayments.contract.UnpackLog(event, "SigningRequested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsSourceEscrowsEnabledIterator is returned from FilterSourceEscrowsEnabled and is used to iterate over the raw logs and unpacked data for SourceEscrowsEnabled events raised by the WalletPayments contract.
type WalletPaymentsSourceEscrowsEnabledIterator struct {
	Event *WalletPaymentsSourceEscrowsEnabled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsSourceEscrowsEnabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsSourceEscrowsEnabled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsSourceEscrowsEnabled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsSourceEscrowsEnabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsSourceEscrowsEnabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsSourceEscrowsEnabled represents a SourceEscrowsEnabled event raised by the WalletPayments contract.
type WalletPaymentsSourceEscrowsEnabled struct {
	SourceId         [32]byte
	CustodianWallets bool
	TeeWallets       bool
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterSourceEscrowsEnabled is a free log retrieval operation binding the contract event 0x1d0c82ef72cce46a7bcbb20cad7bce29f5c3636df2a301f4344bfb7d71aebeed.
//
// Solidity: event SourceEscrowsEnabled(bytes32 indexed sourceId, bool custodianWallets, bool teeWallets)
func (_WalletPayments *WalletPaymentsFilterer) FilterSourceEscrowsEnabled(opts *bind.FilterOpts, sourceId [][32]byte) (*WalletPaymentsSourceEscrowsEnabledIterator, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "SourceEscrowsEnabled", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsSourceEscrowsEnabledIterator{contract: _WalletPayments.contract, event: "SourceEscrowsEnabled", logs: logs, sub: sub}, nil
}

// WatchSourceEscrowsEnabled is a free log subscription operation binding the contract event 0x1d0c82ef72cce46a7bcbb20cad7bce29f5c3636df2a301f4344bfb7d71aebeed.
//
// Solidity: event SourceEscrowsEnabled(bytes32 indexed sourceId, bool custodianWallets, bool teeWallets)
func (_WalletPayments *WalletPaymentsFilterer) WatchSourceEscrowsEnabled(opts *bind.WatchOpts, sink chan<- *WalletPaymentsSourceEscrowsEnabled, sourceId [][32]byte) (event.Subscription, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "SourceEscrowsEnabled", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsSourceEscrowsEnabled)
				if err := _WalletPayments.contract.UnpackLog(event, "SourceEscrowsEnabled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSourceEscrowsEnabled is a log parse operation binding the contract event 0x1d0c82ef72cce46a7bcbb20cad7bce29f5c3636df2a301f4344bfb7d71aebeed.
//
// Solidity: event SourceEscrowsEnabled(bytes32 indexed sourceId, bool custodianWallets, bool teeWallets)
func (_WalletPayments *WalletPaymentsFilterer) ParseSourceEscrowsEnabled(log types.Log) (*WalletPaymentsSourceEscrowsEnabled, error) {
	event := new(WalletPaymentsSourceEscrowsEnabled)
	if err := _WalletPayments.contract.UnpackLog(event, "SourceEscrowsEnabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsSourcesEnabledIterator is returned from FilterSourcesEnabled and is used to iterate over the raw logs and unpacked data for SourcesEnabled events raised by the WalletPayments contract.
type WalletPaymentsSourcesEnabledIterator struct {
	Event *WalletPaymentsSourcesEnabled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsSourcesEnabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsSourcesEnabled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsSourcesEnabled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsSourcesEnabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsSourcesEnabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsSourcesEnabled represents a SourcesEnabled event raised by the WalletPayments contract.
type WalletPaymentsSourcesEnabled struct {
	SourceIds [][32]byte
	Enabled   bool
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSourcesEnabled is a free log retrieval operation binding the contract event 0x70b7ae228ddc8d2b2d780456599c4cd77c53c076f88bf452f12ec5a50f225d6a.
//
// Solidity: event SourcesEnabled(bytes32[] sourceIds, bool enabled)
func (_WalletPayments *WalletPaymentsFilterer) FilterSourcesEnabled(opts *bind.FilterOpts) (*WalletPaymentsSourcesEnabledIterator, error) {

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "SourcesEnabled")
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsSourcesEnabledIterator{contract: _WalletPayments.contract, event: "SourcesEnabled", logs: logs, sub: sub}, nil
}

// WatchSourcesEnabled is a free log subscription operation binding the contract event 0x70b7ae228ddc8d2b2d780456599c4cd77c53c076f88bf452f12ec5a50f225d6a.
//
// Solidity: event SourcesEnabled(bytes32[] sourceIds, bool enabled)
func (_WalletPayments *WalletPaymentsFilterer) WatchSourcesEnabled(opts *bind.WatchOpts, sink chan<- *WalletPaymentsSourcesEnabled) (event.Subscription, error) {

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "SourcesEnabled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsSourcesEnabled)
				if err := _WalletPayments.contract.UnpackLog(event, "SourcesEnabled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSourcesEnabled is a log parse operation binding the contract event 0x70b7ae228ddc8d2b2d780456599c4cd77c53c076f88bf452f12ec5a50f225d6a.
//
// Solidity: event SourcesEnabled(bytes32[] sourceIds, bool enabled)
func (_WalletPayments *WalletPaymentsFilterer) ParseSourcesEnabled(log types.Log) (*WalletPaymentsSourcesEnabled, error) {
	event := new(WalletPaymentsSourcesEnabled)
	if err := _WalletPayments.contract.UnpackLog(event, "SourcesEnabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsSourcesRegisteredIterator is returned from FilterSourcesRegistered and is used to iterate over the raw logs and unpacked data for SourcesRegistered events raised by the WalletPayments contract.
type WalletPaymentsSourcesRegisteredIterator struct {
	Event *WalletPaymentsSourcesRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsSourcesRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsSourcesRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsSourcesRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsSourcesRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsSourcesRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsSourcesRegistered represents a SourcesRegistered event raised by the WalletPayments contract.
type WalletPaymentsSourcesRegistered struct {
	Registrations []ISourceConfigSourceRegistration
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterSourcesRegistered is a free log retrieval operation binding the contract event 0xf985fef73e1a4e9b26adfb93d7561232237050e9131cc92986ead5ec1c066405.
//
// Solidity: event SourcesRegistered((bytes32,bytes32,bytes32,uint8,uint8)[] registrations)
func (_WalletPayments *WalletPaymentsFilterer) FilterSourcesRegistered(opts *bind.FilterOpts) (*WalletPaymentsSourcesRegisteredIterator, error) {

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "SourcesRegistered")
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsSourcesRegisteredIterator{contract: _WalletPayments.contract, event: "SourcesRegistered", logs: logs, sub: sub}, nil
}

// WatchSourcesRegistered is a free log subscription operation binding the contract event 0xf985fef73e1a4e9b26adfb93d7561232237050e9131cc92986ead5ec1c066405.
//
// Solidity: event SourcesRegistered((bytes32,bytes32,bytes32,uint8,uint8)[] registrations)
func (_WalletPayments *WalletPaymentsFilterer) WatchSourcesRegistered(opts *bind.WatchOpts, sink chan<- *WalletPaymentsSourcesRegistered) (event.Subscription, error) {

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "SourcesRegistered")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsSourcesRegistered)
				if err := _WalletPayments.contract.UnpackLog(event, "SourcesRegistered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSourcesRegistered is a log parse operation binding the contract event 0xf985fef73e1a4e9b26adfb93d7561232237050e9131cc92986ead5ec1c066405.
//
// Solidity: event SourcesRegistered((bytes32,bytes32,bytes32,uint8,uint8)[] registrations)
func (_WalletPayments *WalletPaymentsFilterer) ParseSourcesRegistered(log types.Log) (*WalletPaymentsSourcesRegistered, error) {
	event := new(WalletPaymentsSourcesRegistered)
	if err := _WalletPayments.contract.UnpackLog(event, "SourcesRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsTimelockedGovernanceCallCanceledIterator is returned from FilterTimelockedGovernanceCallCanceled and is used to iterate over the raw logs and unpacked data for TimelockedGovernanceCallCanceled events raised by the WalletPayments contract.
type WalletPaymentsTimelockedGovernanceCallCanceledIterator struct {
	Event *WalletPaymentsTimelockedGovernanceCallCanceled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsTimelockedGovernanceCallCanceledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsTimelockedGovernanceCallCanceled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsTimelockedGovernanceCallCanceled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsTimelockedGovernanceCallCanceledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsTimelockedGovernanceCallCanceledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsTimelockedGovernanceCallCanceled represents a TimelockedGovernanceCallCanceled event raised by the WalletPayments contract.
type WalletPaymentsTimelockedGovernanceCallCanceled struct {
	EncodedCallHash [32]byte
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterTimelockedGovernanceCallCanceled is a free log retrieval operation binding the contract event 0x69b058d6225c01c1f2a25801ca5b05705fa2e9118e93d518390ba804398c87b1.
//
// Solidity: event TimelockedGovernanceCallCanceled(bytes32 encodedCallHash)
func (_WalletPayments *WalletPaymentsFilterer) FilterTimelockedGovernanceCallCanceled(opts *bind.FilterOpts) (*WalletPaymentsTimelockedGovernanceCallCanceledIterator, error) {

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "TimelockedGovernanceCallCanceled")
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsTimelockedGovernanceCallCanceledIterator{contract: _WalletPayments.contract, event: "TimelockedGovernanceCallCanceled", logs: logs, sub: sub}, nil
}

// WatchTimelockedGovernanceCallCanceled is a free log subscription operation binding the contract event 0x69b058d6225c01c1f2a25801ca5b05705fa2e9118e93d518390ba804398c87b1.
//
// Solidity: event TimelockedGovernanceCallCanceled(bytes32 encodedCallHash)
func (_WalletPayments *WalletPaymentsFilterer) WatchTimelockedGovernanceCallCanceled(opts *bind.WatchOpts, sink chan<- *WalletPaymentsTimelockedGovernanceCallCanceled) (event.Subscription, error) {

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "TimelockedGovernanceCallCanceled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsTimelockedGovernanceCallCanceled)
				if err := _WalletPayments.contract.UnpackLog(event, "TimelockedGovernanceCallCanceled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTimelockedGovernanceCallCanceled is a log parse operation binding the contract event 0x69b058d6225c01c1f2a25801ca5b05705fa2e9118e93d518390ba804398c87b1.
//
// Solidity: event TimelockedGovernanceCallCanceled(bytes32 encodedCallHash)
func (_WalletPayments *WalletPaymentsFilterer) ParseTimelockedGovernanceCallCanceled(log types.Log) (*WalletPaymentsTimelockedGovernanceCallCanceled, error) {
	event := new(WalletPaymentsTimelockedGovernanceCallCanceled)
	if err := _WalletPayments.contract.UnpackLog(event, "TimelockedGovernanceCallCanceled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsTimelockedGovernanceCallExecutedIterator is returned from FilterTimelockedGovernanceCallExecuted and is used to iterate over the raw logs and unpacked data for TimelockedGovernanceCallExecuted events raised by the WalletPayments contract.
type WalletPaymentsTimelockedGovernanceCallExecutedIterator struct {
	Event *WalletPaymentsTimelockedGovernanceCallExecuted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsTimelockedGovernanceCallExecutedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsTimelockedGovernanceCallExecuted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsTimelockedGovernanceCallExecuted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsTimelockedGovernanceCallExecutedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsTimelockedGovernanceCallExecutedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsTimelockedGovernanceCallExecuted represents a TimelockedGovernanceCallExecuted event raised by the WalletPayments contract.
type WalletPaymentsTimelockedGovernanceCallExecuted struct {
	EncodedCallHash [32]byte
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterTimelockedGovernanceCallExecuted is a free log retrieval operation binding the contract event 0xec1225e5a8a8acb91e03ce648c683c74f5d152a775b9715980999441d714c44f.
//
// Solidity: event TimelockedGovernanceCallExecuted(bytes32 encodedCallHash)
func (_WalletPayments *WalletPaymentsFilterer) FilterTimelockedGovernanceCallExecuted(opts *bind.FilterOpts) (*WalletPaymentsTimelockedGovernanceCallExecutedIterator, error) {

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "TimelockedGovernanceCallExecuted")
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsTimelockedGovernanceCallExecutedIterator{contract: _WalletPayments.contract, event: "TimelockedGovernanceCallExecuted", logs: logs, sub: sub}, nil
}

// WatchTimelockedGovernanceCallExecuted is a free log subscription operation binding the contract event 0xec1225e5a8a8acb91e03ce648c683c74f5d152a775b9715980999441d714c44f.
//
// Solidity: event TimelockedGovernanceCallExecuted(bytes32 encodedCallHash)
func (_WalletPayments *WalletPaymentsFilterer) WatchTimelockedGovernanceCallExecuted(opts *bind.WatchOpts, sink chan<- *WalletPaymentsTimelockedGovernanceCallExecuted) (event.Subscription, error) {

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "TimelockedGovernanceCallExecuted")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsTimelockedGovernanceCallExecuted)
				if err := _WalletPayments.contract.UnpackLog(event, "TimelockedGovernanceCallExecuted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTimelockedGovernanceCallExecuted is a log parse operation binding the contract event 0xec1225e5a8a8acb91e03ce648c683c74f5d152a775b9715980999441d714c44f.
//
// Solidity: event TimelockedGovernanceCallExecuted(bytes32 encodedCallHash)
func (_WalletPayments *WalletPaymentsFilterer) ParseTimelockedGovernanceCallExecuted(log types.Log) (*WalletPaymentsTimelockedGovernanceCallExecuted, error) {
	event := new(WalletPaymentsTimelockedGovernanceCallExecuted)
	if err := _WalletPayments.contract.UnpackLog(event, "TimelockedGovernanceCallExecuted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsXrpEscrowInstructedIterator is returned from FilterXrpEscrowInstructed and is used to iterate over the raw logs and unpacked data for XrpEscrowInstructed events raised by the WalletPayments contract.
type WalletPaymentsXrpEscrowInstructedIterator struct {
	Event *WalletPaymentsXrpEscrowInstructed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsXrpEscrowInstructedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsXrpEscrowInstructed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsXrpEscrowInstructed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsXrpEscrowInstructedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsXrpEscrowInstructedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsXrpEscrowInstructed represents a XrpEscrowInstructed event raised by the WalletPayments contract.
type WalletPaymentsXrpEscrowInstructed struct {
	WalletId      [32]byte
	AccountHash   [32]byte
	PaymentId     uint64
	ReissueNumber uint64
	MaxFee        *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterXrpEscrowInstructed is a free log retrieval operation binding the contract event 0x640409e3fbc404449242f01968d21140c80c055a1fc02dcb6b273ea112b0d7ea.
//
// Solidity: event XrpEscrowInstructed(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed paymentId, uint64 reissueNumber, uint256 maxFee)
func (_WalletPayments *WalletPaymentsFilterer) FilterXrpEscrowInstructed(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, paymentId []uint64) (*WalletPaymentsXrpEscrowInstructedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var paymentIdRule []interface{}
	for _, paymentIdItem := range paymentId {
		paymentIdRule = append(paymentIdRule, paymentIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "XrpEscrowInstructed", walletIdRule, accountHashRule, paymentIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsXrpEscrowInstructedIterator{contract: _WalletPayments.contract, event: "XrpEscrowInstructed", logs: logs, sub: sub}, nil
}

// WatchXrpEscrowInstructed is a free log subscription operation binding the contract event 0x640409e3fbc404449242f01968d21140c80c055a1fc02dcb6b273ea112b0d7ea.
//
// Solidity: event XrpEscrowInstructed(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed paymentId, uint64 reissueNumber, uint256 maxFee)
func (_WalletPayments *WalletPaymentsFilterer) WatchXrpEscrowInstructed(opts *bind.WatchOpts, sink chan<- *WalletPaymentsXrpEscrowInstructed, walletId [][32]byte, accountHash [][32]byte, paymentId []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var paymentIdRule []interface{}
	for _, paymentIdItem := range paymentId {
		paymentIdRule = append(paymentIdRule, paymentIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "XrpEscrowInstructed", walletIdRule, accountHashRule, paymentIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsXrpEscrowInstructed)
				if err := _WalletPayments.contract.UnpackLog(event, "XrpEscrowInstructed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseXrpEscrowInstructed is a log parse operation binding the contract event 0x640409e3fbc404449242f01968d21140c80c055a1fc02dcb6b273ea112b0d7ea.
//
// Solidity: event XrpEscrowInstructed(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed paymentId, uint64 reissueNumber, uint256 maxFee)
func (_WalletPayments *WalletPaymentsFilterer) ParseXrpEscrowInstructed(log types.Log) (*WalletPaymentsXrpEscrowInstructed, error) {
	event := new(WalletPaymentsXrpEscrowInstructed)
	if err := _WalletPayments.contract.UnpackLog(event, "XrpEscrowInstructed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WalletPaymentsXrpEscrowNullifiedIterator is returned from FilterXrpEscrowNullified and is used to iterate over the raw logs and unpacked data for XrpEscrowNullified events raised by the WalletPayments contract.
type WalletPaymentsXrpEscrowNullifiedIterator struct {
	Event *WalletPaymentsXrpEscrowNullified // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *WalletPaymentsXrpEscrowNullifiedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WalletPaymentsXrpEscrowNullified)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(WalletPaymentsXrpEscrowNullified)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *WalletPaymentsXrpEscrowNullifiedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WalletPaymentsXrpEscrowNullifiedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WalletPaymentsXrpEscrowNullified represents a XrpEscrowNullified event raised by the WalletPayments contract.
type WalletPaymentsXrpEscrowNullified struct {
	WalletId      [32]byte
	AccountHash   [32]byte
	PaymentId     uint64
	ReissueNumber uint64
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterXrpEscrowNullified is a free log retrieval operation binding the contract event 0xd2c7db85228a98047b912c5299fbfa11eea5c515d146595684b121280883076a.
//
// Solidity: event XrpEscrowNullified(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed paymentId, uint64 reissueNumber)
func (_WalletPayments *WalletPaymentsFilterer) FilterXrpEscrowNullified(opts *bind.FilterOpts, walletId [][32]byte, accountHash [][32]byte, paymentId []uint64) (*WalletPaymentsXrpEscrowNullifiedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var paymentIdRule []interface{}
	for _, paymentIdItem := range paymentId {
		paymentIdRule = append(paymentIdRule, paymentIdItem)
	}

	logs, sub, err := _WalletPayments.contract.FilterLogs(opts, "XrpEscrowNullified", walletIdRule, accountHashRule, paymentIdRule)
	if err != nil {
		return nil, err
	}
	return &WalletPaymentsXrpEscrowNullifiedIterator{contract: _WalletPayments.contract, event: "XrpEscrowNullified", logs: logs, sub: sub}, nil
}

// WatchXrpEscrowNullified is a free log subscription operation binding the contract event 0xd2c7db85228a98047b912c5299fbfa11eea5c515d146595684b121280883076a.
//
// Solidity: event XrpEscrowNullified(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed paymentId, uint64 reissueNumber)
func (_WalletPayments *WalletPaymentsFilterer) WatchXrpEscrowNullified(opts *bind.WatchOpts, sink chan<- *WalletPaymentsXrpEscrowNullified, walletId [][32]byte, accountHash [][32]byte, paymentId []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var accountHashRule []interface{}
	for _, accountHashItem := range accountHash {
		accountHashRule = append(accountHashRule, accountHashItem)
	}
	var paymentIdRule []interface{}
	for _, paymentIdItem := range paymentId {
		paymentIdRule = append(paymentIdRule, paymentIdItem)
	}

	logs, sub, err := _WalletPayments.contract.WatchLogs(opts, "XrpEscrowNullified", walletIdRule, accountHashRule, paymentIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WalletPaymentsXrpEscrowNullified)
				if err := _WalletPayments.contract.UnpackLog(event, "XrpEscrowNullified", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseXrpEscrowNullified is a log parse operation binding the contract event 0xd2c7db85228a98047b912c5299fbfa11eea5c515d146595684b121280883076a.
//
// Solidity: event XrpEscrowNullified(bytes32 indexed walletId, bytes32 indexed accountHash, uint64 indexed paymentId, uint64 reissueNumber)
func (_WalletPayments *WalletPaymentsFilterer) ParseXrpEscrowNullified(log types.Log) (*WalletPaymentsXrpEscrowNullified, error) {
	event := new(WalletPaymentsXrpEscrowNullified)
	if err := _WalletPayments.contract.UnpackLog(event, "XrpEscrowNullified", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
