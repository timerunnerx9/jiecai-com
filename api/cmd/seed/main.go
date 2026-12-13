package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"jiecai.com/api/internal/store"
)

func main() {
	mock := flag.Bool("mock", false, "seed idempotent sandbox mock data (Postgres / Neon only)")
	allowLocal := flag.Bool("allow-local", false, "with -mock, allow non-Neon Postgres (never use against prod)")
	flag.Parse()

	if *mock {
		if err := seedMock(*allowLocal); err != nil {
			log.Fatalf("mock seed: %v", err)
		}
		return
	}

	seedLocalDev()
}

// seedLocalDev is the original SQLite/Postgres-friendly demo seed for local development.
func seedLocalDev() {
	st, err := store.OpenFromEnv(filepath.Join(".", "jiecai.db"))
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer st.Close()
	log.Printf("seed db driver=%s", st.Driver())

	hash, err := bcrypt.GenerateFromPassword([]byte("test123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	now := time.Now().UTC()

	volunteerID := uuid.NewString()
	if existing, err := st.GetUserByEmail("volunteer@jiecai.test"); err == nil {
		volunteerID = existing.ID
		fmt.Println("volunteer already exists:", existing.Email)
	} else {
		if err := st.CreateUser(&store.User{
			ID:           volunteerID,
			Name:         "王志愿",
			Email:        "volunteer@jiecai.test",
			Phone:        "+15551001001",
			AuthProvider: "password",
			PasswordHash: string(hash),
			CreatedAt:    now,
		}); err != nil {
			log.Fatalf("create volunteer user: %v", err)
		}
		fmt.Println("created volunteer@jiecai.test / test123")
	}

	if err := st.UpsertVolunteer(&store.Volunteer{
		UserID:    volunteerID,
		FullName:  "王志愿",
		Phone:     "+15551001001",
		Email:     "volunteer@jiecai.test",
		State:     "CA",
		City:      "San Jose",
		Languages: "中文, English",
		Bio:       "可晚上回电，协助整理报案材料",
		CreatedAt: now,
	}); err != nil {
		log.Fatalf("volunteer profile: %v", err)
	}
	if err := st.SetVolunteer(volunteerID, true); err != nil {
		log.Fatalf("set volunteer: %v", err)
	}

	if _, err := st.GetUserByEmail("user@jiecai.test"); err != nil {
		if err := st.CreateUser(&store.User{
			ID:           uuid.NewString(),
			Name:         "李同学",
			Email:        "user@jiecai.test",
			Phone:        "+15552002002",
			AuthProvider: "password",
			PasswordHash: string(hash),
			CreatedAt:    now,
		}); err != nil {
			log.Fatalf("create user: %v", err)
		}
		fmt.Println("created user@jiecai.test / test123")
	} else {
		fmt.Println("user already exists: user@jiecai.test")
	}

	if _, err := st.GetUserByEmail("test@jiecai.com"); err != nil {
		if err := st.CreateUser(&store.User{
			ID:           uuid.NewString(),
			Name:         "测试账号",
			Email:        "test@jiecai.com",
			Phone:        "+15554004004",
			AuthProvider: "password",
			PasswordHash: string(hash),
			CreatedAt:    now,
		}); err != nil {
			log.Fatalf("create test user: %v", err)
		}
		fmt.Println("created test@jiecai.com / test123")
	} else {
		fmt.Println("user already exists: test@jiecai.com")
	}

	samples := []store.HelpRequest{
		{
			Story:       "时间：前天下午约 3 点\n地点：家附近的超市门口\n人物：我本人，一名陌生人\n事件：被陌生人辱骂并推搡，手机被摔坏\n诉求：希望志愿者回电，帮我整理英文报案说明",
			Phone:       "+15553003001",
			Email:       "help1@example.com",
			ContactName: "小陈",
			State:       "NY",
			City:        "Brooklyn",
			Status:      "new",
		},
		{
			Story:       "时间：今天早上 8 点\n地点：Queens 某超市门口\n人物：我，一名陌生男子\n事件：手机被抢，监控可能拍到\n诉求：协助报警并说明经过",
			Phone:       "+15553003002",
			ContactName: "阿美",
			State:       "NY",
			City:        "Queens",
			Status:      "new",
		},
		{
			Story:       "时间：上周六下午\n地点：Brooklyn 租住房\n人物：我与房东\n事件：押金纠纷，房东威胁不退钱并拿走证件复印件\n诉求：想了解如何正式报案或保留证据",
			Phone:       "+15553003003",
			Email:       "help3@example.com",
			ContactName: "周先生",
			State:       "NY",
			City:        "Brooklyn",
			Status:      "contacted",
			Notes:       "已首次回电，对方希望周末再联系",
		},
	}

	existing, err := st.ListHelpRequests()
	if err != nil {
		log.Fatalf("list: %v", err)
	}
	if len(existing) >= 3 {
		fmt.Printf("help requests already present (%d); skip inserting samples\n", len(existing))
	} else {
		offsets := []time.Duration{-72 * time.Hour, -24 * time.Hour, -6 * time.Hour}
		for i, sample := range samples {
			sample.ID = uuid.NewString()
			created := now
			if i < len(offsets) {
				created = now.Add(offsets[i])
			}
			sample.CreatedAt = created
			sample.UpdatedAt = created
			if err := st.CreateHelpRequest(&sample); err != nil {
				log.Fatalf("create help: %v", err)
			}
			fmt.Println("created help request:", sample.ContactName, sample.Status)
		}
	}

	fmt.Println()
	fmt.Println("Mock accounts")
	fmt.Println("  volunteer: volunteer@jiecai.test / test123  (short: test / test123)")
	fmt.Println("  user:      user@jiecai.test / test123       (short: user / test123)")
	fmt.Println("  test:      test@jiecai.com / test123")
	fmt.Println("Open http://localhost:3000")
	fmt.Println("  我需要帮助 → 直接填表（无需登录）")
	fmt.Println("  我是志愿者 → 用 volunteer 账号登录 → 互助工作台看 mock 请求")
	fmt.Println()
	fmt.Println("For the full sandbox Neon dataset, use: go run ./cmd/seed -mock")
}
