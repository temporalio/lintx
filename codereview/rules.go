package codereview

import "slices"

// The rule IDs.
const (
	idDocSentence         = "doc-comment-sentence"
	idContextInStruct     = "context-in-struct"
	idCustomContext       = "custom-context-type"
	idContextKey          = "context-key-type"
	idCopyLock            = "copy-lock"
	idEmptySlice          = "empty-slice-literal"
	idInBandError         = "in-band-error"
	idIndentErrorFlow     = "indent-error-flow"
	idInterfaceInConsumer = "interface-in-consumer"
	idReturnConcrete      = "return-concrete-type"
	idUnusedInterface     = "unused-interface"
	idInterfaceForMock    = "interface-for-mock"
	idNamedResults        = "named-results"
	idSmallPointer        = "pointer-to-small-value"
	idSynchronous         = "synchronous-functions"
	idFailureMessage      = "test-failure-message"
	idGotBeforeWant       = "got-before-want"
)

// table describes the package's rules.
func table() []entry {
	return slices.Concat(
		docRules(),
		contextRules(),
		copyLockRules(),
		sliceRules(),
		errorRules(),
		goroutineRules(),
		interfaceRules(),
		resultRules(),
		paramRules(),
		failureMessageRules(),
	)
}
