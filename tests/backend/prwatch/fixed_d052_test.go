package prwatch_test

// D-052 (REQ-07-034): PR events by me or by a bot are ignored for every role; a human
// other's merge is heard.

import (
	"testing"

	"claude-remote/github"
	"claude-remote/prwatch"
)

func TestFixed_D052_SelfAndBotEventsIgnored(t *testing.T) {
	c := prwatch.Ctx{MyLogin: "me", PRAuthor: "author", IReviewed: true}
	for _, kind := range []string{prwatch.KindReview, prwatch.KindReviewComment, prwatch.KindIssueComment, prwatch.KindPush, prwatch.KindMerged, prwatch.KindClosed} {
		for _, who := range []github.User{{Login: "me"}, {Login: "renovate", Type: "Bot"}, {Login: "dependabot[bot]"}} {
			ev := prwatch.Event{Kind: kind, Author: who, ToMe: true}
			for _, role := range []prwatch.Role{prwatch.Requester, prwatch.Reviewer} {
				if got := prwatch.Classify(role, c, ev); got != prwatch.Ignore {
					t.Errorf("%s by %s as %v = %v, want Ignore", kind, who.Login, role, got)
				}
			}
		}
	}
	if got := prwatch.Classify(prwatch.Reviewer, c, prwatch.Event{Kind: prwatch.KindMerged, Author: github.User{Login: "x"}}); got != prwatch.Push {
		t.Errorf("a human other's merge = %v, want Push", got)
	}
}
