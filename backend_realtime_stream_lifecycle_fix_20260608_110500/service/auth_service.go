package service

import (
	"errors"
	"strings"

	"manajemen_message/dto"
	"manajemen_message/model"
	"manajemen_message/repository"
	"manajemen_message/utils"
)

type AuthService struct {
	akunRepo     *repository.AkunRepository
	petugasRepo  *repository.PetugasRepository
	instansiRepo *repository.InstansiRepository
}

func NewAuthService(
	akunRepo *repository.AkunRepository,
	petugasRepo *repository.PetugasRepository,
	instansiRepo *repository.InstansiRepository,
) *AuthService {
	return &AuthService{akunRepo: akunRepo, petugasRepo: petugasRepo, instansiRepo: instansiRepo}
}

func (s *AuthService) Login(username string, password string) (*dto.LoginResponse, error) {
	username = strings.TrimSpace(username)
	if username == "" || strings.TrimSpace(password) == "" {
		return nil, errors.New("username dan password wajib diisi")
	}

	user, found, err := s.akunRepo.GetByUsername(username)
	if err != nil {
		return nil, err
	}
	if !found || !utils.CheckPassword(user.Password, password) {
		return nil, errors.New("username atau password salah")
	}

	petugas, foundPetugas, err := s.petugasRepo.GetByID(int64(user.IDPetugas), user.Level, user.InstansiID)
	if err != nil {
		return nil, err
	}
	if !foundPetugas || (!strings.EqualFold(user.Level, "super_admin") && petugas.StatusPetugas != 1) {
		return nil, errors.New("akun tidak aktif atau petugas tidak tersedia")
	}

	instansi, foundInstansi, err := s.instansiRepo.GetByID(petugas.InstansiID)
	if err != nil {
		return nil, err
	}
	if !foundInstansi || (!strings.EqualFold(user.Level, "super_admin") && instansi.Status != 1) {
		return nil, errors.New("instansi tidak aktif atau tidak tersedia")
	}

	token, err := utils.GenerateToken(user.ID, user.Level, petugas.InstansiID)
	if err != nil {
		return nil, err
	}

	return sessionResponse(token, user, petugas, instansi), nil
}

func (s *AuthService) Session(userID int64, level string, instansiID int64) (*dto.LoginResponse, error) {
	user, found, err := s.akunRepo.GetByID(userID, level, instansiID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errors.New("akun tidak ditemukan")
	}

	petugas, foundPetugas, err := s.petugasRepo.GetByID(user.IDPetugas, user.Level, user.InstansiID)
	if err != nil {
		return nil, err
	}
	if !foundPetugas {
		return nil, errors.New("petugas tidak ditemukan")
	}

	instansi, foundInstansi, err := s.instansiRepo.GetByID(petugas.InstansiID)
	if err != nil {
		return nil, err
	}
	if !foundInstansi {
		return nil, errors.New("instansi tidak ditemukan")
	}

	return sessionResponse("", user, petugas, instansi), nil
}

func (s *AuthService) UpdateProfile(userID int64, level string, instansiID int64, req dto.UpdateProfileRequest) (*dto.LoginResponse, error) {
	user, found, err := s.akunRepo.GetByID(userID, level, instansiID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errors.New("akun tidak ditemukan")
	}

	username := strings.TrimSpace(req.Username)
	if username != "" && username != user.Username {
		exists, err := s.akunRepo.IsUsernameExistsExceptID(username, user.ID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("username sudah digunakan")
		}
		if err := s.akunRepo.Update(user.ID, model.Akun{Username: username}, nil, false, level, instansiID); err != nil {
			return nil, err
		}
	}

	petugas := model.Petugas{StatusPetugas: -1}
	if strings.TrimSpace(req.NamaPetugas) != "" {
		petugas.NamaPetugas = strings.TrimSpace(req.NamaPetugas)
	}
	if strings.TrimSpace(req.NikPetugas) != "" {
		petugas.NikPetugas = strings.TrimSpace(req.NikPetugas)
	}
	if strings.TrimSpace(req.TeleponPetugas) != "" {
		petugas.TeleponPetugas = strings.TrimSpace(req.TeleponPetugas)
	}
	if petugas.NamaPetugas != "" || petugas.NikPetugas != "" || petugas.TeleponPetugas != "" {
		if err := s.petugasRepo.Update(user.IDPetugas, petugas, level, instansiID); err != nil {
			return nil, err
		}
	}

	return s.Session(userID, level, instansiID)
}

func (s *AuthService) ChangePassword(userID int64, level string, instansiID int64, req dto.ChangePasswordRequest) error {
	user, found, err := s.akunRepo.GetByIDWithPassword(userID, level, instansiID)
	if err != nil {
		return err
	}
	if !found {
		return errors.New("akun tidak ditemukan")
	}
	if !utils.CheckPassword(user.Password, req.CurrentPassword) {
		return errors.New("password lama tidak sesuai")
	}
	hash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	return s.akunRepo.Update(user.ID, model.Akun{Password: hash}, nil, false, level, instansiID)
}

func sessionResponse(token string, user model.Akun, petugas model.Petugas, instansi model.Instansi) *dto.LoginResponse {
	user.Password = ""
	instansi.TokenInstansi = ""
	return &dto.LoginResponse{Token: token, User: user, Petugas: petugas, Instansi: instansi}
}
