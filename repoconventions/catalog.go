package repoconventions

import "github.com/temporalio/lintx/internal/rule"

// sourceGuide is the source the rules come from.
const sourceGuide = "Temporal convention"

// The rule IDs.
const (
	idIntegrationTag    = "integration-tag-tests-only"
	idDockerTestsTagged = "docker-tests-tagged"
	idSignatureLayout   = "signature-layout"
	idRapidTests        = "rapid-property-tests"
	idTimeDomains       = "time-domain-mixing"
	idShardAddTasks     = "shard-addtasks-converted"
	idSkippedOnce       = "skipped-duration-once"
	idHistoricalOffset  = "historical-offset"
)

// catalog describes the package's rules.
func catalog() []rule.Info {
	return []rule.Info{
		{ID: idIntegrationTag, Source: sourceGuide, Summary: "the integration build tag is used only on test files"},
		{ID: idDockerTestsTagged, Source: sourceGuide, Summary: "a test that needs Docker carries the integration build tag"},
		{ID: idSignatureLayout, Source: sourceGuide, Summary: "a split signature has every parameter on one line or one parameter per line"},
		{ID: idRapidTests, Source: sourceGuide, Summary: "every package with logic over inputs has a pgregory.net/rapid property test"},
		{ID: idTimeDomains, Source: sourceGuide, Summary: "no arithmetic or comparison between logical and physical timestamps"},
		{ID: idShardAddTasks, Source: sourceGuide, Summary: "ShardContext.AddTasks needs an explicit logical-to-physical conversion"},
		{ID: idSkippedOnce, Source: sourceGuide, Summary: "subtract AccumulatedSkippedDuration exactly once per value"},
		{ID: idHistoricalOffset, Source: sourceGuide, Summary: "convert a historical timestamp with the offset recorded at that time"},
	}
}
