//go:build sqlite || sqlite3

package scenario

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"path"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	_ "modernc.org/sqlite"

	"github.com/arran4/goa4web/config"
	"github.com/arran4/goa4web/core/common"
	"github.com/arran4/goa4web/database"
	"github.com/arran4/goa4web/handlers/auth"
	"github.com/arran4/goa4web/internal/app/dbstart"
	"github.com/arran4/goa4web/internal/db"
	"github.com/arran4/goa4web/internal/sqlutil"
	"github.com/arran4/goa4web/internal/upload"
	"github.com/arran4/goa4web/migrations"
	"github.com/arran4/goa4web/testdata/scenarios"
)

// scenarioMemoryUploadProviderName identifies the filesystem-free test upload provider.
const scenarioMemoryUploadProviderName = "scenario-memory-test-upload"

type memoryScenarioUploadProvider struct {
	files map[string][]byte
}

func (p *memoryScenarioUploadProvider) Check(context.Context) error { return nil }

func (p *memoryScenarioUploadProvider) Write(_ context.Context, name string, data []byte) error {
	p.files[name] = bytes.Clone(data)
	return nil
}

func (p *memoryScenarioUploadProvider) Read(_ context.Context, name string) ([]byte, error) {
	data, ok := p.files[name]
	if !ok {
		return nil, fmt.Errorf("file %q not found", name)
	}
	return bytes.Clone(data), nil
}

func (p *memoryScenarioUploadProvider) Cleanup(context.Context, int64) error { return nil }

func scenarioJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 3))
	img.Set(0, 0, color.RGBA{R: 0x20, G: 0x70, B: 0xb0, A: 0xff})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("encode scenario JPEG: %v", err)
	}
	return buf.Bytes()
}

func TestApplyScenarioWithRealSQLiteDB(t *testing.T) {
	ctx := context.Background()

	dbConn, err := sql.Open("sqlite", "file:scenario_real_sqlite_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("sql.Open sqlite: %v", err)
	}
	t.Cleanup(func() {
		_ = dbConn.Close()
	})

	// 1. Apply schema migrations in-memory
	if err := dbstart.Apply(ctx, dbConn, migrations.FS, false, "sqlite3"); err != nil {
		t.Fatalf("dbstart.Apply: %v", err)
	}

	// 2. Apply database seed SQL (roles, role grants, etc.)
	seedSQL := database.SeedSQLForDriver("sqlite3")
	if err := sqlutil.RunStatements(ctx, dbConn, strings.NewReader(string(seedSQL))); err != nil {
		t.Fatalf("run seed SQL: %v", err)
	}

	// 3. Seed default language
	if _, err := dbConn.ExecContext(ctx, `INSERT INTO language (id, nameof) VALUES (1, 'English');`); err != nil {
		t.Fatalf("insert default language: %v", err)
	}

	querier := db.NewForDriver(dbConn, "sqlite3")
	uploadProvider := &memoryScenarioUploadProvider{files: make(map[string][]byte)}
	upload.RegisterProvider(scenarioMemoryUploadProviderName, func(*config.RuntimeConfig) upload.Provider {
		return uploadProvider
	})
	cfg := &config.RuntimeConfig{
		DBDriver:            "sqlite3",
		ImageUploadProvider: scenarioMemoryUploadProviderName,
		ImageCacheProvider:  scenarioMemoryUploadProviderName,
	}
	cd := common.NewCoreData(ctx, querier, cfg)

	// Step A: Security boundary verification before scenario apply.
	// Create a baseline user with 'user' role and verify that on a freshly seeded database without the scenario,
	// normal users with the 'user' role DO NOT implicitly possess privateforum see/view/create grants.
	initUserRes, err := querier.SystemInsertUser(ctx, sql.NullString{String: "baseline_user", Valid: true})
	if err != nil {
		t.Fatalf("insert baseline user: %v", err)
	}
	baselineUID := int32(initUserRes)
	if err := querier.SystemCreateUserRole(ctx, db.SystemCreateUserRoleParams{
		UsersIdusers: baselineUID,
		Name:         "user",
	}); err != nil {
		t.Fatalf("assign user role: %v", err)
	}

	baselineCD := cd.ForUser(baselineUID)
	if baselineCD.HasGrant("privateforum", "topic", "create", 0) {
		t.Fatal("security violation: baseline user unexpectedly has global privateforum create permission before scenario apply")
	}
	if baselineCD.HasGrant("privateforum", "topic", "see", 0) {
		t.Fatal("security violation: baseline user unexpectedly has global privateforum see permission before scenario apply")
	}
	if baselineCD.HasGrant("privateforum", "topic", "view", 0) {
		t.Fatal("security violation: baseline user unexpectedly has global privateforum view permission before scenario apply")
	}

	// Step B: Self-provisioning scenario.
	// Scenario explicitly defines users, grants required privateforum permissions directly to Alice and Bob via user.grant,
	// and creates the private forum between Alice and Bob.
	runner := NewRunner(cd)

	scenarioTxt := `-- scenario.meta --
Format: goa4web-scenario/v1
Name: real-db-private-forum
Description: Real in-memory SQLite integration test for permission provisioning and private topic creation

-- 01-alice.event --
Op: user.create
Ref: alice
Username: alice
Email: alice@example.test
Password: alice-password123
At: 2026-08-01T09:00:00Z

-- 02-enable-alice.event --
Op: user.enable
Actor: admin
User: alice
At: 2026-08-01T09:01:00Z

-- 021-assign-alice-administrator.event --
Op: user.role.assign
Actor: admin
User: alice
Role: administrator
At: 2026-08-01T09:01:15Z

-- 022-grant-alice-see.event --
Op: user.grant
User: alice
Section: privateforum
Item: topic
Action: see
At: 2026-08-01T09:01:30Z

-- 023-grant-alice-view.event --
Op: user.grant
User: alice
Section: privateforum
Item: topic
Action: view
At: 2026-08-01T09:01:40Z

-- 024-grant-alice-create.event --
Op: user.grant
User: alice
Section: privateforum
Item: topic
Action: create
At: 2026-08-01T09:01:45Z

-- 025-grant-alice-image-upload.event --
Op: user.grant
User: alice
Section: images
Item: upload
Action: post
At: 2026-08-01T09:01:50Z

-- 03-bob.event --
Op: user.create
Ref: bob
Username: bob
Email: bob@example.test
Password: bob-password456
At: 2026-08-01T09:02:00Z

-- 04-enable-bob.event --
Op: user.enable
Actor: admin
User: bob
At: 2026-08-01T09:03:00Z

-- 042-grant-bob-see.event --
Op: user.grant
User: bob
Section: privateforum
Item: topic
Action: see
At: 2026-08-01T09:03:30Z

-- 043-grant-bob-view.event --
Op: user.grant
User: bob
Section: privateforum
Item: topic
Action: view
At: 2026-08-01T09:03:40Z

-- 05-forum.event --
Op: private-forum.create
Ref: staff-room
Actor: alice
Participant: bob
Title: Staff Room
Description: Private discussion between Alice and Bob
At: 2026-08-01T09:05:00Z

-- 06-staff-thread.event --
Op: forum.thread.create
Ref: staff-thread
Actor: alice
Topic: staff-room
Asset: assets/welcome.jpg
At: 2026-08-01T09:10:00Z

-- 07-grant-alice-append.event --
Op: user.grant
User: alice
Section: privateforum_thread
Item: thread
ItemRef: staff-thread
Action: append
At: 2026-08-01T09:15:00Z
`

	assetData := scenarioJPEG(t)
	sc, err := Parse([]byte(scenarioTxt), fstest.MapFS{
		"assets/welcome.jpg": &fstest.MapFile{Data: assetData},
	})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	res, err := runner.Apply(ctx, sc)
	if err != nil {
		t.Fatalf("runner.Apply failed: %v", err)
	}

	if res.EventsApplied != 14 {
		t.Errorf("expected 14 events applied, got %d", res.EventsApplied)
	}

	// Step C: Verify that baseline user STILL has no privateforum permissions after scenario apply
	if baselineCD.HasGrant("privateforum", "topic", "create", 0) {
		t.Fatal("security violation: baseline user unexpectedly gained privateforum create permission after scenario apply")
	}
	if baselineCD.HasGrant("privateforum", "topic", "see", 0) {
		t.Fatal("security violation: baseline user unexpectedly gained privateforum see permission after scenario apply")
	}
	if baselineCD.HasGrant("privateforum", "topic", "view", 0) {
		t.Fatal("security violation: baseline user unexpectedly gained privateforum view permission after scenario apply")
	}

	aliceUID, ok := res.Registry.ResolveUser("alice")
	if !ok || aliceUID == 0 {
		t.Fatalf("failed to resolve alice user ref: %d (ok=%v)", aliceUID, ok)
	}

	bobUID, ok := res.Registry.ResolveUser("bob")
	if !ok || bobUID == 0 {
		t.Fatalf("failed to resolve bob user ref: %d (ok=%v)", bobUID, ok)
	}

	aliceCD := cd.ForUser(aliceUID)
	bobCD := cd.ForUser(bobUID)
	if !aliceCD.HasGrant("role", "", "moderator", 0) {
		t.Error("expected Alice to receive administrator role grants through user.role.assign")
	}
	if bobCD.HasGrant("role", "", "moderator", 0) {
		t.Error("expected Bob to remain unaffected by Alice's user.role.assign")
	}

	// Verify that the permissions are now established specifically for Alice and Bob
	if !aliceCD.HasGrant("privateforum", "topic", "create", 0) {
		t.Error("expected Alice to have global privateforum create permission after user.grant")
	}
	if !aliceCD.HasGrant("privateforum", "topic", "see", 0) {
		t.Error("expected Alice to have global privateforum see permission after user.grant")
	}
	if !aliceCD.HasGrant("privateforum", "topic", "view", 0) {
		t.Error("expected Alice to have global privateforum view permission after user.grant")
	}
	if !bobCD.HasGrant("privateforum", "topic", "see", 0) {
		t.Error("expected Bob to have global privateforum see permission after user.grant")
	}
	if !bobCD.HasGrant("privateforum", "topic", "view", 0) {
		t.Error("expected Bob to have global privateforum view permission after user.grant")
	}
	if bobCD.HasGrant("privateforum", "topic", "create", 0) {
		t.Error("expected Bob NOT to have global privateforum create permission since it was not granted")
	}

	topicIDVal, ok := res.Registry.Resolve(RefTypeForum, "staff-room")
	if !ok || topicIDVal == nil {
		t.Fatalf("failed to resolve staff-room forum ref (ok=%v)", ok)
	}
	topicID, ok := topicIDVal.(int32)
	if !ok || topicID == 0 {
		t.Fatalf("expected int32 topic ID, got %T (%v)", topicIDVal, topicIDVal)
	}

	// Verify topic exists in real database
	topic, err := querier.GetForumTopicById(ctx, topicID)
	if err != nil {
		t.Fatalf("GetForumTopicById: %v", err)
	}
	if topic.Title.String != "Staff Room" {
		t.Errorf("topic title = %q, want 'Staff Room'", topic.Title.String)
	}
	if topic.Description.String != "Private discussion between Alice and Bob" {
		t.Errorf("topic description = %q, want 'Private discussion between Alice and Bob'", topic.Description.String)
	}

	// Verify Alice permissions on the private topic
	for _, act := range []string{"see", "view", "post", "reply"} {
		if !aliceCD.HasGrant("privateforum", "topic", act, topicID) {
			t.Errorf("expected Alice to have grant %s on private topic %d", act, topicID)
		}
	}

	// Verify Bob permissions on the private topic
	for _, act := range []string{"see", "view", "post", "reply"} {
		if !bobCD.HasGrant("privateforum", "topic", act, topicID) {
			t.Errorf("expected Bob to have grant %s on private topic %d", act, topicID)
		}
	}

	threadIDVal, ok := res.Registry.Resolve(RefTypeThread, "staff-thread")
	if !ok || threadIDVal == nil {
		t.Fatalf("failed to resolve staff-thread ref (ok=%v)", ok)
	}
	threadID, ok := threadIDVal.(int32)
	if !ok || threadID <= 0 {
		t.Fatalf("expected positive int32 thread ID, got %T (%v)", threadIDVal, threadIDVal)
	}

	if !aliceCD.HasGrant("privateforum_thread", "thread", "append", threadID) {
		t.Errorf("expected Alice to have explicitly granted 'append' permission on thread %d", threadID)
	}

	prepared, err := common.PrepareImageUpload(assetData, "welcome.jpg")
	if err != nil {
		t.Fatalf("prepare expected scenario image: %v", err)
	}
	imageName := prepared.ID + prepared.Ext
	uploadName := path.Join(prepared.ID[:2], prepared.ID[2:4], imageName)
	if stored, err := uploadProvider.Read(ctx, uploadName); err != nil || !bytes.Equal(stored, assetData) {
		t.Fatalf("normal upload storage did not retain scenario image: data=%d err=%v", len(stored), err)
	}
	if len(uploadProvider.files) < 2 {
		t.Fatalf("expected original image and generated thumbnail in provider, got %d files", len(uploadProvider.files))
	}
	comments, err := querier.GetCommentsByThreadIdForUser(ctx, db.GetCommentsByThreadIdForUserParams{
		ViewerID: aliceUID,
		ThreadID: threadID,
		UserID:   sql.NullInt32{Int32: aliceUID, Valid: true},
	})
	if err != nil || len(comments) != 1 {
		t.Fatalf("load scenario thread comment: comments=%d err=%v", len(comments), err)
	}
	if !strings.Contains(comments[0].Text.String, "[img=image:"+imageName+"]") {
		t.Errorf("thread content does not reference stored image: %q", comments[0].Text.String)
	}
	if rendered := aliceCD.MapImageURL("img", "image:"+imageName); !strings.Contains(rendered, "/images/image/"+imageName) {
		t.Errorf("stored image does not map to normal HTTP image route: %q", rendered)
	}

	// Verify passwords in real database
	var alicePasswd, aliceAlg string
	err = dbConn.QueryRowContext(ctx, `SELECT passwd, passwd_algorithm FROM passwords WHERE users_idusers = ?;`, aliceUID).Scan(&alicePasswd, &aliceAlg)
	if err != nil {
		t.Fatalf("query alice password: %v", err)
	}
	if !auth.VerifyPassword("alice-password123", alicePasswd, aliceAlg) {
		t.Error("alice password hash verification failed for 'alice-password123'")
	}

	var bobPasswd, bobAlg string
	err = dbConn.QueryRowContext(ctx, `SELECT passwd, passwd_algorithm FROM passwords WHERE users_idusers = ?;`, bobUID).Scan(&bobPasswd, &bobAlg)
	if err != nil {
		t.Fatalf("query bob password: %v", err)
	}
	if !auth.VerifyPassword("bob-password456", bobPasswd, bobAlg) {
		t.Error("bob password hash verification failed for 'bob-password456'")
	}
}

func TestSeedSQLDoesNotContainPrivateForumGrants(t *testing.T) {
	for _, driver := range []string{"mysql", "sqlite3"} {
		seed := string(database.SeedSQLForDriver(driver))
		if strings.Contains(seed, "privateforum") {
			t.Errorf("seed SQL for driver %q must not contain privateforum grants", driver)
		}
	}
}

func TestApplyCommittedNewsScenarioWithRealSQLiteDB(t *testing.T) {
	ctx := context.Background()
	dbConn, err := sql.Open("sqlite", "file:scenario_news_sqlite_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("sql.Open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = dbConn.Close() })

	if err := dbstart.Apply(ctx, dbConn, migrations.FS, false, "sqlite3"); err != nil {
		t.Fatalf("dbstart.Apply: %v", err)
	}
	if err := sqlutil.RunStatements(ctx, dbConn, strings.NewReader(string(database.SeedSQLForDriver("sqlite3")))); err != nil {
		t.Fatalf("run seed SQL: %v", err)
	}
	if _, err := dbConn.ExecContext(ctx, `INSERT INTO language (id, nameof) VALUES (1, 'English');`); err != nil {
		t.Fatalf("insert default language: %v", err)
	}

	sc, err := ParseFS(scenarios.FS, "200-news/scenario.txtar")
	if err != nil {
		t.Fatalf("ParseFS committed news scenario: %v", err)
	}
	querier := db.NewForDriver(dbConn, "sqlite3")
	cd := common.NewCoreData(ctx, querier, &config.RuntimeConfig{DBDriver: "sqlite3"})
	result, err := NewRunner(cd).Apply(ctx, sc)
	if err != nil {
		t.Fatalf("apply committed news scenario: %v", err)
	}
	if result.EventsApplied != 12 {
		t.Errorf("events applied = %d, want 12", result.EventsApplied)
	}

	readerID, ok := result.Registry.ResolveUser("reader")
	if !ok {
		t.Fatal("reader reference was not bound")
	}
	newsValue, ok := result.Registry.Resolve(RefTypeNews, "launch")
	if !ok {
		t.Fatal("news reference was not bound")
	}
	newsID, ok := newsValue.(int32)
	if !ok {
		t.Fatalf("news reference type = %T, want int32", newsValue)
	}

	readerCD := cd.ForUser(readerID)
	posts, err := readerCD.LatestNewsList(0, 10)
	if err != nil {
		t.Fatalf("list news through CoreData: %v", err)
	}
	if len(posts) != 1 || posts[0].Idsitenews != newsID {
		t.Fatalf("listed news = %#v, want post %d", posts, newsID)
	}
	post := posts[0]
	if post.News.String != "Goa4Web 2.0 is now available." || post.LanguageID.Int32 != 1 {
		t.Errorf("listed post = %#v, want expected text and language", post)
	}
	wantPublishedAt := time.Date(2026, time.August, 3, 9, 0, 0, 0, time.UTC)
	if !post.Occurred.Valid || !post.Occurred.Time.Equal(wantPublishedAt) {
		t.Errorf("post occurred = %v, want %v", post.Occurred, wantPublishedAt)
	}
	if post.ForumthreadID == 0 {
		t.Fatal("news reply did not create a backing discussion thread")
	}

	comments, err := readerCD.SectionThreadComments("news", "post", post.ForumthreadID)
	if err != nil {
		t.Fatalf("view backing news discussion: %v", err)
	}
	if len(comments) != 1 || comments[0].Text.String != "Congratulations to everyone involved!" {
		t.Fatalf("news discussion comments = %#v", comments)
	}
	wantReplyAt := time.Date(2026, time.August, 3, 10, 0, 0, 0, time.UTC)
	if !comments[0].Written.Valid || !comments[0].Written.Time.Equal(wantReplyAt) {
		t.Errorf("reply written = %v, want %v", comments[0].Written, wantReplyAt)
	}
}
