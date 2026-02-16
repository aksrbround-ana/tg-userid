package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"go.uber.org/zap"
)

// flow реализует интерфейс auth.UserAuthenticator.
type flow struct {
	phone string
}

func (f flow) Phone(_ context.Context) (string, error) {
	return f.phone, nil
}

func (f flow) Password(_ context.Context) (string, error) {
	fmt.Print("Enter 2FA password (if enabled): ")
	var pwd string
	fmt.Scanln(&pwd)
	return pwd, nil
}

func (flow) SignUp(_ context.Context) (auth.UserInfo, error) {
	return auth.UserInfo{}, fmt.Errorf("signup not supported")
}

func (flow) AcceptTermsOfService(_ context.Context, tos tg.HelpTermsOfService) error {
	fmt.Printf("Accept TOS: %s\n", tos.Text)
	return nil
}

// Code запрашивает у пользователя код подтверждения.
func (f flow) Code(ctx context.Context, sentCode *tg.AuthSentCode) (string, error) {
	fmt.Print("Enter code: ")
	var code string
	fmt.Scanln(&code)
	return code, nil
}

func main() {
	// Настройка флагов командной строки
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [-phone PHONE] <username>\n", os.Args[0])
		flag.PrintDefaults()
	}
	var phone string
	flag.StringVar(&phone, "phone", "", "your phone number (international format, e.g. +79161234567)")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Error: username is required")
		flag.Usage()
		os.Exit(2)
	}
	username := strings.TrimPrefix(args[0], "@")

	// Чтение API credentials из переменных окружения
	appIDStr := os.Getenv("APP_ID")
	appHash := os.Getenv("APP_HASH")
	if appIDStr == "" || appHash == "" {
		log.Fatal("❌ Переменные окружения APP_ID и APP_HASH должны быть установлены. Получите их на my.telegram.org")
	}
	appID, err := strconv.Atoi(appIDStr)
	if err != nil {
		log.Fatalf("APP_ID must be an integer: %v", err)
	}

	// Папка для сохранения сессии
	sessionDir := "./session"
	if err := os.MkdirAll(sessionDir, 0700); err != nil {
		log.Fatal("Не удалось создать папку для сессии:", err)
	}
	sessionFile := filepath.Join(sessionDir, "session.json")

	// Создание клиента
	client := telegram.NewClient(
		appID, appHash,
		telegram.Options{
			SessionStorage: &telegram.FileSessionStorage{Path: sessionFile},
			Logger:         zap.NewNop(),
		},
	)

	// Запуск клиента и авторизация
	err = client.Run(context.Background(), func(ctx context.Context) error {
		if phone == "" {
			fmt.Print("Введите номер телефона (международный формат, например +79161234567): ")
			fmt.Scanln(&phone)
		}

		f := flow{phone: phone}
		// Авторизация, если ещё не авторизованы
		if err := client.Auth().IfNecessary(ctx, auth.NewFlow(f, auth.SendCodeOptions{})); err != nil {
			return fmt.Errorf("auth failed: %w", err)
		}

		// Поиск пользователя по username
		api := client.API()
		resolved, err := api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{Username: username})
		if err != nil {
			return fmt.Errorf("resolve username failed: %w", err)
		}

		if len(resolved.Users) == 0 {
			return fmt.Errorf("пользователь с username @%s не найден", username)
		}
		user := resolved.Users[0]
		u, ok := user.(*tg.User)
		if !ok {
			return fmt.Errorf("найденный объект не является пользователем")
		}

		fmt.Printf("✅ ID пользователя @%s: %d\n", username, u.ID)
		return nil
	})

	if err != nil {
		log.Fatal("Ошибка при выполнении:", err)
	}
}