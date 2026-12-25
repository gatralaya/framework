// Package collectionstore — definisi koleksi global POC.
package collectionstore

const (
	UsersCollection               = "users"
	OTPCollection                 = "auth_otps"
	JobsCollection                = "jobs"
	SchedulesCollection           = "schedules"
	UserProvisioningCollection    = "user_provisioning"
	GlobalFeedPostsCollection     = "global_feed_posts"
	GlobalFeedDeletionsCollection = "global_feed_post_deletions"
)

// GlobalCollectionSpecs mengembalikan definisi koleksi yang berada pada database kontrol.
func GlobalCollectionSpecs() []CollectionSpec {
	return []CollectionSpec{
		{
			Name: UsersCollection,
			Fields: []Field{
				{Key: "email", Type: FieldText, Required: true, Indexed: true},
				{Key: "email_norm", Type: FieldText, Required: true, Indexed: true},
			},
			Indexes: []IndexSpec{
				{Fields: []string{"email_norm"}, Unique: true},
			},
		},
		{
			Name: OTPCollection,
			Fields: []Field{
				{Key: "code_hash", Type: FieldText, Required: true},
				{Key: "expires_at", Type: FieldInteger, Required: true, Indexed: true},
				{Key: "requested_at", Type: FieldInteger, Required: true},
				{Key: "attempts", Type: FieldInteger, Required: true},
			},
		},
		{
			Name: JobsCollection,
			Fields: []Field{
				{Key: "name", Type: FieldText, Required: true, Indexed: true},
				{Key: "status", Type: FieldText, Required: true, Indexed: true},
				{Key: "run_at", Type: FieldDatetime, Required: true, Indexed: true},
				{Key: "attempts", Type: FieldInteger, Required: true},
				{Key: "max_attempts", Type: FieldInteger, Required: true},
				{Key: "dedupe_key", Type: FieldText, Indexed: true},
				{Key: "last_error", Type: FieldText},
				{Key: "result", Type: FieldText},
				{Key: "locked_by", Type: FieldText},
				{Key: "locked_at", Type: FieldDatetime},
				{Key: "updated_at", Type: FieldDatetime, Required: true, Indexed: true},
			},
			Indexes: []IndexSpec{
				{Fields: []string{"status", "run_at"}},
				{Fields: []string{"dedupe_key"}, Unique: true},
			},
		},
		{
			Name: SchedulesCollection,
			Fields: []Field{
				{Key: "last_run_at", Type: FieldDatetime, Required: true, Indexed: true},
			},
		},
		{
			Name: UserProvisioningCollection,
			Fields: []Field{
				{Key: "email_norm", Type: FieldText, Required: true, Indexed: true},
				{Key: "status", Type: FieldText, Required: true},
				{Key: "step", Type: FieldText, Required: true},
				{Key: "attempts", Type: FieldInteger, Required: true},
				{Key: "last_error", Type: FieldText},
				{Key: "updated_at", Type: FieldDatetime, Required: true, Indexed: true},
			},
			Indexes: []IndexSpec{
				{Fields: []string{"email_norm"}, Unique: true},
			},
		},
		{
			Name: GlobalFeedPostsCollection,
			Fields: []Field{
				{Key: "author_id", Type: FieldText, Required: true, Indexed: true},
				{Key: "created_at", Type: FieldDatetime, Required: true, Indexed: true},
				{Key: "expires_at", Type: FieldDatetime, Required: true, Indexed: true},
			},
			Indexes: []IndexSpec{{Fields: []string{"expires_at"}}},
		},
		{Name: GlobalFeedDeletionsCollection},
	}
}
