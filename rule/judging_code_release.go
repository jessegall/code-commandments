//go:build commandments_release

package rule

// releaseJudgingDigest is the digest of every source file a judging runs through, which scripts/release/build takes, so
// a release that changes none of them answers from what the release before it remembered.
var releaseJudgingDigest string

func judgingCode() string {
	if releaseJudgingDigest == "" {
		panic("the digest of the judging code is missing; build with scripts/release/build")
	}

	return releaseJudgingDigest
}
