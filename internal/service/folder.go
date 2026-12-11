package service

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/stpnv0/Shortener/internal/domain"
)

type (
	FolderRepository interface {
		Create(ctx context.Context, userID int, name string) (*domain.Folder, error)
		GetByID(ctx context.Context, userID, id int) (*domain.Folder, error)
		List(ctx context.Context, userID, limit, offset int) ([]domain.Folder, error)
		Update(ctx context.Context, userID, id int, name string) (*domain.Folder, error)
		Delete(ctx context.Context, userID, id int) error
	}

	FolderService struct {
		repo FolderRepository
	}
)

func NewFolderService(repo FolderRepository) *FolderService {
	return &FolderService{repo: repo}
}

func (s *FolderService) CreateFolder(ctx context.Context, userID int, name string) (*domain.Folder, error) {
	name, err := normalizeFolderName(name)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, userID, name)
}

func (s *FolderService) GetFolder(ctx context.Context, userID, id int) (*domain.Folder, error) {
	return s.repo.GetByID(ctx, userID, id)
}

func (s *FolderService) ListFolders(ctx context.Context, userID, limit, offset int) ([]domain.Folder, error) {
	return s.repo.List(ctx, userID, limit, offset)
}

func (s *FolderService) UpdateFolder(ctx context.Context, userID, id int, name string) (*domain.Folder, error) {
	name, err := normalizeFolderName(name)
	if err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, userID, id, name)
}

func (s *FolderService) DeleteFolder(ctx context.Context, userID, id int) error {
	return s.repo.Delete(ctx, userID, id)
}

func normalizeFolderName(name string) (string, error) {
	length := len([]rune(name))
	if length < 3 || length > 100 || strings.ContainsFunc(name, func(r rune) bool {
		return !unicode.IsPrint(r)
	}) {
		return "", fmt.Errorf("%w: folder name must contain 1 to 100 printable characters", domain.ErrInvalidInput)
	}
	return name, nil
}
