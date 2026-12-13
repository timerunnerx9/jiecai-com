package main

import (
	"crypto/rand"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"jiecai.com/api/internal/store"
)

// Neon project IDs (from Neon console / SHOW neon.project_id).
const (
	neonSandboxProjectID = "floral-block-39483452" // project name: jiecai-com
	neonProdProjectID    = "gentle-violet-17805467" // project name: jiecai-com-prod
)

const demoPassword = "test123"

func seedMock(allowLocal bool) error {
	if strings.TrimSpace(os.Getenv("DATABASE_URL")) == "" {
		return fmt.Errorf("DATABASE_URL is required for -mock (Postgres / Neon only; never commit the connection string)")
	}

	st, err := store.OpenFromEnv("")
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer st.Close()

	if st.Driver() != "postgres" {
		return fmt.Errorf("-mock requires Postgres (got driver %q)", st.Driver())
	}

	if err := guardNeonTarget(st, allowLocal); err != nil {
		return err
	}

	demoHash, err := bcrypt.GenerateFromPassword([]byte(demoPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("demo bcrypt: %w", err)
	}
	unusableHash, err := unusableBcryptHash()
	if err != nil {
		return fmt.Errorf("unusable bcrypt: %w", err)
	}

	if err := insertUsers(st, string(demoHash), string(unusableHash)); err != nil {
		return err
	}
	if err := insertVolunteers(st); err != nil {
		return err
	}
	if err := insertHelpRequests(st); err != nil {
		return err
	}
	if err := insertRequestNotes(st); err != nil {
		return err
	}
	if err := insertParticipants(st); err != nil {
		return err
	}
	if err := insertFeatureRequests(st); err != nil {
		return err
	}

	fmt.Println("Sandbox mock seed complete (idempotent; ON CONFLICT DO NOTHING).")
	fmt.Println("Counts expected on empty DB: users 8, volunteers 4, help_requests 8,")
	fmt.Println("  request_notes 6, request_participants 6, feature_requests 5.")
	fmt.Println("Demo logins (see MOCK_ACCOUNTS.md):")
	fmt.Println("  volunteer@jiecai.test / test123  (short: test / test123)")
	fmt.Println("  test2@jiecai.test / test123      (short: test2 / test123; apply as volunteer)")
	fmt.Println("  user@jiecai.test / test123       (short: user / test123)")
	fmt.Println("Other seeded users have unusable random bcrypt hashes.")
	return nil
}

func guardNeonTarget(st *store.Store, allowLocal bool) error {
	var projectID string
	err := st.QueryRow(`SHOW neon.project_id`).Scan(&projectID)
	if err != nil {
		if allowLocal {
			fmt.Println("warning: neon.project_id unavailable; continuing with -allow-local")
			return nil
		}
		return fmt.Errorf("could not read neon.project_id (%v); refuse to seed without Neon target check (pass -allow-local only for local non-Neon Postgres)", err)
	}
	projectID = strings.TrimSpace(projectID)
	switch projectID {
	case neonSandboxProjectID:
		fmt.Printf("neon.project_id=%s (sandbox jiecai-com) — ok\n", projectID)
		return nil
	case neonProdProjectID:
		return fmt.Errorf("refusing to seed Neon production project jiecai-com-prod (%s)", projectID)
	default:
		if allowLocal {
			fmt.Printf("warning: unexpected neon.project_id=%s; continuing with -allow-local\n", projectID)
			return nil
		}
		return fmt.Errorf("refusing to seed unexpected Neon project_id %q (want sandbox %s / jiecai-com)", projectID, neonSandboxProjectID)
	}
}

func unusableBcryptHash() ([]byte, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	return bcrypt.GenerateFromPassword(secret, bcrypt.DefaultCost)
}

func mustTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, err = time.Parse(time.RFC3339, s)
		if err != nil {
			panic(err)
		}
	}
	return t
}

func insertUsers(st *store.Store, demoHash, unusableHash string) error {
	type row struct {
		id, name, email, phone string
		isVolunteer            bool
		hash                   string
		created                string
	}
	rows := []row{
		{"8e8e2807-4b85-5213-9d40-2589878f0ec3", "王志愿", "volunteer@jiecai.test", "+15551001001", true, demoHash, "2026-11-13T16:53:30.074Z"},
		{"0b7f5dde-c746-5b5d-9eb8-b84eacc62f58", "李同学", "user@jiecai.test", "+15552002002", false, demoHash, "2026-11-18T16:53:30.074Z"},
		{"5e5f2a1c-7d3b-5c2e-9a41-2b7e0c6d8f12", "测试用户2", "test2@jiecai.test", "+15552002003", false, demoHash, "2026-11-20T16:53:30.074Z"},
		{"27f072a4-bb8f-552a-ba08-1b25bbd75785", "陈美玲", "meiling.chen@example.com", "+15553003101", true, unusableHash, "2026-11-23T16:53:30.074Z"},
		{"26cf45cb-420a-55f9-b4a7-beeecc5a40b7", "张伟", "wei.zhang@example.com", "+15553003102", true, unusableHash, "2026-11-25T16:53:30.074Z"},
		{"84b55058-b44e-527a-ad33-8dda84546e27", "林晓雨", "xiaoyu.lin@example.com", "+15553003103", true, unusableHash, "2026-12-01T16:53:30.074Z"},
		{"135176fc-471b-5a88-8db7-68cc91408573", "赵明", "ming.zhao@example.com", "+15553003104", false, unusableHash, "2026-12-04T16:53:30.074Z"},
		{"fb8b920e-3cc9-5df6-8793-41f3351ed104", "刘芳", "fang.liu@example.com", "+15553003105", false, unusableHash, "2026-12-09T16:53:30.074Z"},
	}
	for _, r := range rows {
		_, err := st.Exec(`
			INSERT INTO users (id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, created_at)
			VALUES ($1, $2, $3, $4, '', 'password', $5, $6, $7)
			ON CONFLICT (id) DO NOTHING`,
			r.id, r.name, r.email, r.phone, r.hash, r.isVolunteer, mustTime(r.created),
		)
		if err != nil {
			return fmt.Errorf("insert user %s: %w", r.email, err)
		}
	}
	fmt.Println("users: upserted (8 fixed IDs)")
	return nil
}

func insertVolunteers(st *store.Store) error {
	type row struct {
		userID, fullName, phone, email, state, city, languages, bio, created string
	}
	rows := []row{
		{"8e8e2807-4b85-5213-9d40-2589878f0ec3", "王志愿", "+15551001001", "volunteer@jiecai.test", "CA", "San Jose", "中文, English", "可晚上回电，协助整理报案材料", "2026-11-13T16:53:30.074Z"},
		{"27f072a4-bb8f-552a-ba08-1b25bbd75785", "陈美玲", "+15553003101", "meiling.chen@example.com", "TX", "Plano", "中文, English, 粤语", "熟悉德州警署报案流程，周末可协助", "2026-11-23T16:53:30.074Z"},
		{"26cf45cb-420a-55f9-b4a7-beeecc5a40b7", "张伟", "+15553003102", "wei.zhang@example.com", "NY", "Flushing", "中文, English", "律师助理，可协助整理英文说明", "2026-11-25T16:53:30.074Z"},
		{"84b55058-b44e-527a-ad33-8dda84546e27", "林晓雨", "+15553003103", "xiaoyu.lin@example.com", "WA", "Seattle", "中文, English", "社工背景，可陪同报警和联系保险", "2026-12-01T16:53:30.074Z"},
	}
	for _, r := range rows {
		t := mustTime(r.created)
		_, err := st.Exec(`
			INSERT INTO volunteers (user_id, full_name, phone, email, state, city, languages, bio, status, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'approved', $9, $10)
			ON CONFLICT (user_id) DO NOTHING`,
			r.userID, r.fullName, r.phone, r.email, r.state, r.city, r.languages, r.bio, t, t,
		)
		if err != nil {
			return fmt.Errorf("insert volunteer %s: %w", r.fullName, err)
		}
	}
	fmt.Println("volunteers: upserted (4 fixed IDs)")
	return nil
}

func insertHelpRequests(st *store.Store) error {
	type row struct {
		id, shortID, userID, story, phone, email, contact, status, state, city, created string
	}
	rows := []row{
		{
			"b8baee84-1844-598c-8399-5a1f93b6ad7d", "JC-B8BA", "fb8b920e-3cc9-5df6-8793-41f3351ed104",
			"时间：上周\n地点：Seattle 唐人街附近\n事件：接到冒充移民局的诈骗电话，已转账部分金额\n诉求：希望了解如何报警和冻结账户",
			"+15553003005", "fang.liu@example.com", "刘芳", "resolved", "WA", "Seattle", "2026-12-03T16:53:30.074Z",
		},
		{
			"15693ff6-24d5-543d-9926-c4c73c8223b1", "JC-1569", "",
			"时间：本周一\n地点：Dallas 工作场所\n事件：同事言语威胁并损坏个人财物\n诉求：想了解是否可以申请保护令",
			"+15553003007", "", "孙女士", "contacted", "TX", "Dallas", "2026-12-09T16:53:30.074Z",
		},
		{
			"c6026ae5-133a-5abb-b4b6-d45ec7ad3d3e", "JC-C602", "",
			"时间：上周六下午\n地点：Brooklyn 租住房\n人物：我与房东\n事件：押金纠纷，房东威胁不退钱并拿走证件复印件\n诉求：想了解如何正式报案或保留证据",
			"+15553003003", "", "周先生", "contacted", "NY", "Brooklyn", "2026-12-10T16:53:30.074Z",
		},
		{
			"f167365f-35dd-5d80-ad67-ef7e332c30d2", "JC-F167", "135176fc-471b-5a88-8db7-68cc91408573",
			"时间：前天晚上\n地点：Plano 公寓停车场\n事件：车窗被砸，车内物品被盗\n诉求：需要中文志愿者协助向警方补充说明并联系保险公司",
			"+15553003004", "ming.zhao@example.com", "赵明", "in_progress", "TX", "Plano", "2026-12-11T16:53:30.074Z",
		},
		{
			"b1414f81-10e5-54f9-87e7-b899a52c1a57", "JC-B141", "",
			"时间：昨晚\n地点：Houston 家中\n事件：邻居持续骚扰并敲门\n诉求：希望有人陪同报警",
			"+15553003008", "help8@example.com", "吴先生", "in_progress", "TX", "Houston", "2026-12-12T10:53:30.074Z",
		},
		{
			"9cdd006b-8a20-55d4-81e8-6a6b67876c3b", "JC-9CDD", "0b7f5dde-c746-5b5d-9eb8-b84eacc62f58",
			"时间：昨天中午\n地点：San Jose 学校附近\n事件：孩子在学校被同学欺凌，家长担心\n诉求：希望志愿者协助与学校和警方沟通",
			"+15553003006", "user@jiecai.test", "李同学", "new", "CA", "San Jose", "2026-12-12T20:53:30.074Z",
		},
		{
			"1116f08d-2833-5943-bdc8-b9d0dd757d32", "JC-1116", "",
			"时间：前天下午约 3 点\n地点：家附近的超市门口\n人物：我本人，一名陌生人\n事件：被陌生人辱骂并推搡，手机被摔坏\n诉求：希望志愿者回电，帮我整理英文报案说明",
			"+15553003001", "help1@example.com", "小陈", "new", "NY", "Brooklyn", "2026-12-13T10:53:30.074Z",
		},
		{
			"a86e0c2b-97b9-5e7a-b777-6c2a6ae0331b", "JC-A86E", "",
			"时间：今天早上 8 点\n地点：Queens 某超市门口\n人物：我，一名陌生男子\n事件：手机被抢，监控可能拍到\n诉求：协助报警并说明经过",
			"+15553003002", "", "阿美", "contacted", "NY", "Queens", "2026-12-13T14:53:30.074Z",
		},
	}
	for _, r := range rows {
		t := mustTime(r.created)
		var userID any
		if r.userID != "" {
			userID = r.userID
		} else {
			userID = nil
		}
		stage := stageFromStatus(r.status)
		_, err := st.Exec(`
			INSERT INTO help_requests (id, short_id, user_id, story, phone, email, contact_name, status, stage, state, city, notes, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, '', $12, $13)
			ON CONFLICT (id) DO NOTHING`,
			r.id, r.shortID, userID, r.story, r.phone, r.email, r.contact, r.status, stage, r.state, r.city, t, t,
		)
		if err != nil {
			return fmt.Errorf("insert help_request %s: %w", r.shortID, err)
		}
		// Deterministic event id derived from the help request id (no personal data).
		eventID := "a" + strings.TrimPrefix(r.id, r.id[:1])
		_, _ = st.Exec(`
			INSERT INTO help_request_stage_events (id, help_request_id, from_stage, to_stage, changed_by_user_id, changed_by_name, created_at)
			VALUES ($1, $2, '', $3, NULL, '', $4)
			ON CONFLICT (id) DO NOTHING`,
			eventID, r.id, stage, t,
		)
	}
	fmt.Println("help_requests: upserted (8 fixed IDs; statuses + stages)")
	return nil
}

func stageFromStatus(status string) string {
	switch status {
	case "contacted":
		return "callback_confirm"
	case "in_progress":
		return "gathering_info"
	case "resolved", "closed":
		return "follow_up"
	default:
		return "received"
	}
}

func insertRequestNotes(st *store.Store) error {
	type row struct {
		id, helpID, volID, volName, body, created string
	}
	rows := []row{
		{"5f9c87a3-61c3-52ca-b4c7-2ef292ea8d8f", "b8baee84-1844-598c-8399-5a1f93b6ad7d", "84b55058-b44e-527a-ad33-8dda84546e27", "林晓雨", "已协助报警并联系银行冻结账户，案件处理完毕。", "2026-12-05T16:53:30.074Z"},
		{"ab77a2ee-6875-531e-8c00-eb665769d83b", "15693ff6-24d5-543d-9926-c4c73c8223b1", "27f072a4-bb8f-552a-ba08-1b25bbd75785", "陈美玲", "已回电，解释了保护令的申请流程，对方考虑中。", "2026-12-10T08:53:30.074Z"},
		{"c9569134-9bd7-5a16-97fb-e4ec80491503", "c6026ae5-133a-5abb-b4b6-d45ec7ad3d3e", "26cf45cb-420a-55f9-b4a7-beeecc5a40b7", "张伟", "已电话联系周先生，约定明天晚上回电，先收集租约和付款记录。", "2026-12-11T04:53:30.074Z"},
		{"dccbe784-8b67-53b6-8ae7-fe1caba7d4ee", "f167365f-35dd-5d80-ad67-ef7e332c30d2", "27f072a4-bb8f-552a-ba08-1b25bbd75785", "陈美玲", "已陪同赵明到 Plano 警局补充笔录，等待案件编号。", "2026-12-12T04:53:30.074Z"},
		{"8631b996-3bb9-5757-9c49-901548a9de3d", "b1414f81-10e5-54f9-87e7-b899a52c1a57", "8e8e2807-4b85-5213-9d40-2589878f0ec3", "王志愿", "远程协助整理事件时间线，建议保留监控录像。", "2026-12-12T20:53:30.074Z"},
		{"cfb8531a-9b02-56df-b25d-8d12de450fcd", "f167365f-35dd-5d80-ad67-ef7e332c30d2", "27f072a4-bb8f-552a-ba08-1b25bbd75785", "陈美玲", "保险公司已立案，需要警方报告副本。", "2026-12-13T04:53:30.074Z"},
	}
	for _, r := range rows {
		_, err := st.Exec(`
			INSERT INTO request_notes (id, help_request_id, volunteer_user_id, volunteer_name, body, created_at)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (id) DO NOTHING`,
			r.id, r.helpID, r.volID, r.volName, r.body, mustTime(r.created),
		)
		if err != nil {
			return fmt.Errorf("insert request_note %s: %w", r.id, err)
		}
	}
	fmt.Println("request_notes: upserted (6 fixed IDs)")
	return nil
}

func insertParticipants(st *store.Store) error {
	type row struct {
		helpID, volID, fullName, joined string
	}
	rows := []row{
		{"b8baee84-1844-598c-8399-5a1f93b6ad7d", "84b55058-b44e-527a-ad33-8dda84546e27", "林晓雨", "2026-12-04T16:53:30.074Z"},
		{"15693ff6-24d5-543d-9926-c4c73c8223b1", "27f072a4-bb8f-552a-ba08-1b25bbd75785", "陈美玲", "2026-12-10T04:53:30.074Z"},
		{"c6026ae5-133a-5abb-b4b6-d45ec7ad3d3e", "26cf45cb-420a-55f9-b4a7-beeecc5a40b7", "张伟", "2026-12-11T04:53:30.074Z"},
		{"f167365f-35dd-5d80-ad67-ef7e332c30d2", "27f072a4-bb8f-552a-ba08-1b25bbd75785", "陈美玲", "2026-12-12T00:53:30.074Z"},
		{"b1414f81-10e5-54f9-87e7-b899a52c1a57", "8e8e2807-4b85-5213-9d40-2589878f0ec3", "王志愿", "2026-12-12T16:53:30.074Z"},
		{"b1414f81-10e5-54f9-87e7-b899a52c1a57", "27f072a4-bb8f-552a-ba08-1b25bbd75785", "陈美玲", "2026-12-12T18:53:30.074Z"},
	}
	for _, r := range rows {
		_, err := st.Exec(`
			INSERT INTO request_participants (help_request_id, volunteer_user_id, full_name, joined_at)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (help_request_id, volunteer_user_id) DO NOTHING`,
			r.helpID, r.volID, r.fullName, mustTime(r.joined),
		)
		if err != nil {
			return fmt.Errorf("insert participant %s/%s: %w", r.helpID, r.volID, err)
		}
	}
	fmt.Println("request_participants: upserted (6 rows)")
	return nil
}

func insertFeatureRequests(st *store.Store) error {
	type row struct {
		id, body, author, created string
	}
	rows := []row{
		{"e0c31f9b-94e8-507e-a3be-8b9ac5209df6", "希望可以按州筛选互助请求，方便本地志愿者快速找到附近的求助。", "张伟", "2026-11-28T16:53:30.074Z"},
		{"12b3d9ab-179c-5c87-9971-54beafc99767", "能不能增加短信通知？有新的求助时提醒附近的志愿者。", "陈美玲", "2026-12-02T16:53:30.074Z"},
		{"721a20f2-edb3-5ff1-be25-c5aa140c606a", "希望提供常见报警流程的中英文对照模板，方便自己填写。", "匿名", "2026-12-06T16:53:30.074Z"},
		{"8caab567-e4cd-574d-b6bf-9c89cce28564", "建议增加志愿者之间的交接记录，避免重复联系求助人。", "林晓雨", "2026-12-10T16:53:30.074Z"},
		{"1cda3b3d-3d48-5b18-b6a3-073b65e9f7af", "希望手机上也能方便地查看工作台。", "匿名", "2026-12-13T06:53:30.074Z"},
	}
	for _, r := range rows {
		_, err := st.Exec(`
			INSERT INTO feature_requests (id, body, author_name, created_at)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (id) DO NOTHING`,
			r.id, r.body, r.author, mustTime(r.created),
		)
		if err != nil {
			return fmt.Errorf("insert feature_request %s: %w", r.id, err)
		}
	}
	fmt.Println("feature_requests: upserted (5 fixed IDs)")
	return nil
}
