package services

import (
	"context"
	"fmt"

	"github.com/mvial/dvhpro-backend/internal/application/dto"
	"github.com/mvial/dvhpro-backend/internal/ports/repositories"
)

type PrecioService struct {
	precioRepo repositories.PrecioRepository
}

func NewPrecioService(precioRepo repositories.PrecioRepository) *PrecioService {
	return &PrecioService{
		precioRepo: precioRepo,
	}
}

func (s *PrecioService) ObtenerVidrios(ctx context.Context) ([]dto.PrecioVidrioResponse, error) {
	vidrios, err := s.precioRepo.GetVidrios(ctx)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo vidrios: %w", err)
	}

	var result []dto.PrecioVidrioResponse
	for _, v := range vidrios {
		result = append(result, dto.PrecioVidrioResponse{
			ID:         v.ID,
			TipoVidrio: v.TipoVidrio,
			GrosorMM:   v.GrosorMM.String(),
			PrecioM2:   v.PrecioM2.String(),
			Activo:     v.Activo,
		})
	}

	return result, nil
}

func (s *PrecioService) ObtenerSeparadores(ctx context.Context) ([]dto.PrecioSeparadorResponse, error) {
	separadores, err := s.precioRepo.GetSeparadores(ctx)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo separadores: %w", err)
	}

	var result []dto.PrecioSeparadorResponse
	for _, sep := range separadores {
		result = append(result, dto.PrecioSeparadorResponse{
			ID:        sep.ID,
			EspesorMM: sep.EspesorMM.String(),
			Color:     sep.Color,
			PrecioML:  sep.PrecioML.String(),
			Activo:    sep.Activo,
		})
	}

	return result, nil
}

func (s *PrecioService) ObtenerPulidos(ctx context.Context) ([]dto.PrecioPulidoResponse, error) {
	pulidos, err := s.precioRepo.GetPulidos(ctx)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo pulidos: %w", err)
	}

	var result []dto.PrecioPulidoResponse
	for _, p := range pulidos {
		result = append(result, dto.PrecioPulidoResponse{
			ID:         p.ID,
			TipoPulido: p.TipoPulido,
			PrecioML:   p.PrecioML.String(),
			Activo:     p.Activo,
		})
	}

	return result, nil
}

func (s *PrecioService) ObtenerSellos(ctx context.Context) ([]dto.PrecioSelloResponse, error) {
	sellos, err := s.precioRepo.GetSellos(ctx)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo sellos: %w", err)
	}

	var result []dto.PrecioSelloResponse
	for _, sel := range sellos {
		result = append(result, dto.PrecioSelloResponse{
			ID:        sel.ID,
			TipoSello: sel.TipoSello,
			Subtipo:   sel.Subtipo,
			PrecioML:  sel.PrecioML.String(),
			Activo:    sel.Activo,
		})
	}

	return result, nil
}
