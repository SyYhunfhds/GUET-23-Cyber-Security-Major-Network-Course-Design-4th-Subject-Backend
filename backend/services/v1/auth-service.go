package v1

import (
	"backend/DTO"
	"backend/entity/models"
	"crypto/sha1"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrAccountNotFound   = errors.New("无法查询到指定账号")
	ErrAccountMismatched = errors.New("账号密码不匹配")
	ErrDuplicateAccount  = errors.New("用户已存在")
)

func doubleHash(password string) (hash []byte, err error) {

	/*
		之前使用的双重哈希中第一步会创建实例，现在不需要了
		h := sha1.New()
		digest := h.Sum([]byte(password))
	*/

	digest := sha1.Sum([]byte(password))
	digestBytes := digest[:]

	passwordHash, err := bcrypt.GenerateFromPassword(digestBytes, bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	return passwordHash, nil
}
func verifyPasswd(passwdInReq string, hash []byte) (ok bool, err error) {
	digest := sha1.Sum([]byte(passwdInReq))
	digestBytes := digest[:]

	if err = bcrypt.CompareHashAndPassword(hash, digestBytes); err != nil {
		return false, err
	}
	return true, nil
}

type AuthService struct {
	psql *gorm.DB
}

func NewAuthService(psql *gorm.DB) *AuthService {
	return &AuthService{
		psql: psql,
	}
}

func (as *AuthService) Register(req *DTO.UserRegisterDTO) (ok bool, err error) {
	passwordHash, err := doubleHash(req.Password)
	if err != nil {
		return false, err
	}

	newUser := models.Auth{
		Username: req.Username,
		Password: passwordHash,
	}

	err = as.psql.Model(&models.Auth{}).Create(&newUser).Error
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			// sqlErr.Number 包含 MySQL 错误码
			// log.Printf("Psql error code: %v", pgErr.Code)
			// log.Printf("Psql error message: %v", pgErr.Message)
			switch pgErr.Code {
			case "23505": // Duplicate entry
				return false, ErrDuplicateAccount
			default:
				return false, err
			}
		}
		// log.Printf("Psql error: %#v", err)
		return false, err
	}
	ok = true

	return ok, err
}
func (as *AuthService) Login(req *DTO.UserLoginDTO) (ok bool, err error) {
	var found models.Auth
	result := as.psql.Model(&models.Auth{}).
		Where("username = ?", req.Username).
		First(&found).Error
	if result != nil {
		if errors.Is(result, gorm.ErrRecordNotFound) {
			return false, ErrAccountNotFound
		}
		return false, err
	}

	if ok, err = verifyPasswd(req.Password, found.Password); !ok {
		return false, ErrAccountMismatched
	}

	ok = true

	return ok, err
}
func (as *AuthService) Logout() (ok bool, err error) {
	return ok, err
}

func (as *AuthService) GetUserAuthSess(req *DTO.UserLoginDTO) (auth *DTO.UserAuthSessionDTO, err error) {
	var found DTO.UserAuthSessionDTO
	result := as.psql.Model(&models.Auth{}).
		Where("username = ?", req.Username).
		First(&found).Error
	if result != nil {
		if errors.Is(result, gorm.ErrRecordNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}

	auth = &found

	return auth, nil
}
