package controllers

import (
	"bmstu_diplom/internal/logic/models"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

func CheckRegisterUser(login string, users []models.User) bool {
	for _, user := range users {
		if login == user.Login {
			return true
		}
	}
	return false
}

func AddUser(filename string, user models.User) {
	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()
	writer.Write([]string{strconv.Itoa(user.ID), user.Login, user.Password})

}

func ReadUsers(filename string) ([]models.User, error) {
	// Открываем CSV файл
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	// Создаем новый CSV-ридер
	reader := csv.NewReader(file)
	reader.Comma = ',' // Устанавливаем разделитель

	// Читаем все записи из CSV файла
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("error reading file: %v", err)
	}

	var users []models.User

	// Пропуск заголовка и заполнение данными
	for _, record := range records {

		id, err := strconv.Atoi(record[0])
		if err != nil {
			return nil, fmt.Errorf("error converting id to int: %v", err)
		}

		users = append(users, models.User{
			ID:       id,
			Login:    record[1],
			Password: record[2],
		})
	}
	return users, nil
}

//import (
//	myContext "bmstu_diplom/internal/context"
//	"bmstu_diplom/internal/logic/models"
//	"context"
//	"errors"
//	"fmt"
//	"golang.org/x/crypto/bcrypt"
//	"net/mail"
//	"time"
//)
//
//func AuthByToken(ctx context.Context, token string) (*models.User, error) {
//	myContext.LoggerFromContext(ctx).Infow("auth started", "token", token)
//
//	var claims jwt.RegisteredClaims
//	_, err := jwt.ParseWithClaims(token, &claims, func(_ *jwt.Token) (interface{}, error) {
//		return []byte(u.secretKey), nil
//	})
//
//	if err != nil {
//		if errors.Is(err, jwt.ErrTokenExpired) {
//			myContext.LoggerFromContext(ctx).Warnw("auth failed: expired", "token", token, "error", err)
//		} else {
//			myContext.LoggerFromContext(ctx).Errorw("auth failed", "token", token, "error", err)
//		}
//		return nil, fmt.Errorf("authentification by token: %w", err)
//	}
//
//	id, err := uuid.Parse(claims.ID)
//	if err != nil {
//		myContext.LoggerFromContext(ctx).Errorw("cannot parse token claims", "token", token, "error", err)
//		return nil, fmt.Errorf("parse id: %w", err)
//	}
//
//	user, err := u.userRep.Get(ctx, id)
//	if err != nil {
//		myContext.LoggerFromContext(ctx).Errorw("cannot get user by id", "token", token, "id", id, "error", err)
//		return nil, fmt.Errorf("get: %w", err)
//	}
//
//	myContext.LoggerFromContext(ctx).Infow("auth succeeded", "user", user.Login)
//
//	return user, nil
//}
//
//func RegisterWithToken(ctx context.Context, user *models.User, password string) (string, error) {
//	myContext.LoggerFromContext(ctx).Infow("started registration", "user", user.Login)
//
//	userOld, err := u.userRep.GetByLogin(ctx, user.Login)
//	if err != nil && !errors.Is(err, myErrors.ErrNotFound) {
//		myContext.LoggerFromContext(ctx).Warnw("cannot get user by login", "user", user.Login, "error", err)
//		return "", fmt.Errorf("get: %w", err)
//	}
//
//	if userOld != nil {
//		myContext.LoggerFromContext(ctx).Warnw("user already exists", "user", user.Login)
//		return "", fmt.Errorf("already exists: %w", myErrors.ErrAlreadyExist)
//	}
//
//	if len(password) < MinLengthPassword {
//		myContext.LoggerFromContext(ctx).Errorw("incorrect password", "user", user.Login)
//		return "", fmt.Errorf("password: %w", myErrors.ErrLenPassword)
//	}
//
//	_, err = mail.ParseAddress(user.Email)
//	if err != nil {
//		myContext.LoggerFromContext(ctx).Errorw("incorrect email", "user", user.Login, "error", err)
//		return "", fmt.Errorf("email: %w", myErrors.ErrMail)
//	}
//
//	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
//	user.Password = string(hash)
//
//	err = u.userRep.Insert(ctx, user)
//	if err != nil {
//		myContext.LoggerFromContext(ctx).Errorw("cannot create user", "user", user.Login, "error", err)
//		return "", fmt.Errorf("register: %w", err)
//	}
//
//	ctx = myContext.UserToContext(ctx, user)
//
//	claims := jwt.RegisteredClaims{
//		ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(u.tokenExpiration)),
//		IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
//		ID:        user.ID.String(),
//	}
//
//	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
//	ss, _ := token.SignedString([]byte(u.secretKey))
//
//	myContext.LoggerFromContext(ctx).Infow("registration succeeded", "user", user.Login)
//
//	return ss, nil
//}
//
//func Login(ctx context.Context, login string, password string) (string, error) {
//	myContext.LoggerFromContext(ctx).Infow("started login", "user", login)
//
//	user, err := u.userRep.GetByLogin(ctx, login)
//	if err != nil {
//		myContext.LoggerFromContext(ctx).Warnw("cannot get user by login", "user", login, "error", err)
//		return "", fmt.Errorf("get: %w", err)
//	}
//
//	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
//	if err != nil {
//		myContext.LoggerFromContext(ctx).Warnw("login with wrong password", "user", login, "error", err)
//		return "", fmt.Errorf("cmp hash & password: %w", err)
//	}
//
//	ctx = myContext.UserToContext(ctx, user)
//
//	claims := jwt.RegisteredClaims{
//		ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(u.tokenExpiration)),
//		IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
//		ID:        user.ID.String(),
//	}
//
//	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
//	ss, _ := token.SignedString([]byte(u.secretKey))
//
//	myContext.LoggerFromContext(ctx).Infow("successful login", "user", login)
//
//	return ss, nil
//}
//
//func Create(ctx context.Context, user *models.User) error {
//	myContext.LoggerFromContext(ctx).Infow("start create user", "user", user.Login)
//	userContext, err := myContext.UserFromContext(ctx)
//	if userContext != nil {
//		myContext.LoggerFromContext(ctx).Warnw("user already exists")
//		return fmt.Errorf("user: %w", myErrors.ErrAlreadyExist)
//	}
//
//	if len(user.Password) < MinLengthPassword {
//		myContext.LoggerFromContext(ctx).Warnw("incorrect len password")
//		return fmt.Errorf("password: %w", myErrors.ErrLenPassword)
//	}
//
//	_, err = mail.ParseAddress(user.Email)
//	if err != nil {
//		myContext.LoggerFromContext(ctx).Warnw("incorrect email")
//		return fmt.Errorf("email: %w", myErrors.ErrMail)
//	}
//
//	userRegistered, _ := u.Authorize(ctx, user.Login, user.Password)
//	if userRegistered != nil {
//		myContext.LoggerFromContext(ctx).Warnw("user already exist", "userID", user.ID, "userName", user.Login)
//		return fmt.Errorf("user: %w", myErrors.ErrAlreadyExist)
//	}
//
//	err = u.userRep.Insert(ctx, user)
//	if err != nil {
//		myContext.LoggerFromContext(ctx).Errorw("can't create user", "userID", user.ID, "userName", user.Login, "error", err)
//		return fmt.Errorf("create user: %w", err)
//	}
//	myContext.LoggerFromContext(ctx).Infow("successfully create user", "userID", user.ID, "userName", user.Login)
//	return nil
//}
//
//func Authorize(ctx context.Context, login string, password string) (*models.User, error) {
//	myContext.LoggerFromContext(ctx).Infow("start authorize user", "login", login)
//	user, err := u.userRep.Authorize(ctx, login, password)
//	if err != nil {
//		myContext.LoggerFromContext(ctx).Errorw("can't authorize user", "login", login, "error", err)
//		return nil, fmt.Errorf("authorization user: %w", err)
//	}
//	myContext.LoggerFromContext(ctx).Infow("successfully authorize user", "userID", user.ID, "login", user.Login)
//
//	return user, nil
//}
//
//func Get(ctx context.Context, ID int) (*models.User, error) {
//	user, err := myContext.UserFromContext(ctx)
//	if err != nil {
//		myContext.LoggerFromContext(ctx).Warnw("cannot get user to get user", "error", err)
//		return nil, fmt.Errorf("get context: %w", err)
//	}
//	myContext.LoggerFromContext(ctx).Infow("start get user", "userID", ID)
//	user, err = u.userRep.Get(ctx, ID)
//	if err != nil {
//		myContext.LoggerFromContext(ctx).Errorw("error get user", "error", err)
//		return nil, fmt.Errorf("get user: %w", err)
//	}
//	myContext.LoggerFromContext(ctx).Infow("successfully get user", "userID", user.ID, "userName", user.Login)
//	return user, nil
//}
