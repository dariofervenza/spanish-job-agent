// Package cvref holds the ProfileCVRef aggregate — #6's `profile_cv_refs`
// table: the profile's CV references (path + content hash + format).
// References only — never CV text (#4 re-extracts per startup).
package cvref

import "time"

// ProfileCVRef is a profile CV reference (#6's `profile_cv_refs` table): the
// reference path as written in developer_profile.yaml + its content hash +
// format. References ONLY — no CV text is cached (a changed hash ⇒ the
// consumer re-extracts; #4 owns that rule, and a cache would be a sensitive
// at-rest copy). The (ref, sha256) pair is the DB-enforced dedup key.
type ProfileCVRef struct {
	ID          int64
	Ref         string
	SHA256      string
	Format      string
	FirstSeenAt time.Time
	UpdatedAt   time.Time
}
