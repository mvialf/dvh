package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mvial/dvhpro-backend/internal/adapters/logger"
	"github.com/mvial/dvhpro-backend/internal/application/dto"
	"github.com/mvial/dvhpro-backend/internal/domain/entities"
	"github.com/mvial/dvhpro-backend/internal/ports/repositories"
)

type ClienteService struct {
	clienteRepo repositories.ClienteRepository
}

func NewClienteService(clienteRepo repositories.ClienteRepository) *ClienteService {
	return &ClienteService{
		clienteRepo: clienteRepo,
	}
}

// CrearCliente crea un nuevo cliente
func (s *ClienteService) CrearCliente(ctx context.Context, req dto.CreateClienteRequest) (*dto.ClienteResponse, error) {
	logger.Info().
		Str("nombre", req.Nombre).
		Str("email", req.Email).
		Str("empresa", req.Empresa).
		Msg("Creando nuevo cliente")

	// Crear entidad
	cliente := entities.NewCliente(req.Nombre, req.Email, req.Telefono, req.Empresa)

	// Validar entidad de dominio
	if err := cliente.Validate(); err != nil {
		logger.Error().Err(err).Msg("Error validando cliente")
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Persistir
	if err := s.clienteRepo.Create(ctx, cliente); err != nil {
		logger.Error().Err(err).Str("cliente_id", cliente.ID.String()).Msg("Error creando cliente en BD")
		return nil, fmt.Errorf("error creating cliente: %w", err)
	}

	logger.Info().
		Str("cliente_id", cliente.ID.String()).
		Str("nombre", cliente.Nombre).
		Msg("Cliente creado exitosamente")

	// Mapear a DTO de respuesta
	return &dto.ClienteResponse{
		ID:       cliente.ID,
		Nombre:   cliente.Nombre,
		Email:    cliente.Email,
		Telefono: cliente.Telefono,
		Empresa:  cliente.Empresa,
	}, nil
}

// ObtenerCliente obtiene un cliente por su ID
func (s *ClienteService) ObtenerCliente(ctx context.Context, id uuid.UUID) (*dto.ClienteResponse, error) {
	logger.Debug().Str("cliente_id", id.String()).Msg("Obteniendo cliente por ID")

	cliente, err := s.clienteRepo.GetByID(ctx, id)
	if err != nil {
		logger.Error().Err(err).Str("cliente_id", id.String()).Msg("Cliente no encontrado")
		return nil, fmt.Errorf("cliente not found: %w", err)
	}

	return &dto.ClienteResponse{
		ID:       cliente.ID,
		Nombre:   cliente.Nombre,
		Email:    cliente.Email,
		Telefono: cliente.Telefono,
		Empresa:  cliente.Empresa,
	}, nil
}

// ListarClientes lista clientes con filtros y paginación
func (s *ClienteService) ListarClientes(ctx context.Context, query string, limit, offset int) (*dto.ListClientesResponse, error) {
	logger.Debug().
		Str("query", query).
		Int("limit", limit).
		Int("offset", offset).
		Msg("Listando clientes")

	// Valores por defecto para paginación
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	filters := repositories.ClienteFilters{
		Query:  query,
		Limit:  limit,
		Offset: offset,
	}

	clientes, total, err := s.clienteRepo.List(ctx, filters)
	if err != nil {
		logger.Error().Err(err).Msg("Error listando clientes")
		return nil, fmt.Errorf("error listing clientes: %w", err)
	}

	logger.Info().Int("total", total).Int("returned", len(clientes)).Msg("Clientes listados exitosamente")

	// Mapear a DTOs
	clientesDTO := make([]dto.ClienteResponse, len(clientes))
	for i, c := range clientes {
		clientesDTO[i] = dto.ClienteResponse{
			ID:       c.ID,
			Nombre:   c.Nombre,
			Email:    c.Email,
			Telefono: c.Telefono,
			Empresa:  c.Empresa,
		}
	}

	return &dto.ListClientesResponse{
		Data:  clientesDTO,
		Total: total,
	}, nil
}

// ActualizarCliente actualiza los datos de un cliente existente
func (s *ClienteService) ActualizarCliente(ctx context.Context, id uuid.UUID, req dto.UpdateClienteRequest) (*dto.ClienteResponse, error) {
	logger.Info().
		Str("cliente_id", id.String()).
		Msg("Actualizando cliente")

	// Obtener cliente existente
	cliente, err := s.clienteRepo.GetByID(ctx, id)
	if err != nil {
		logger.Error().Err(err).Str("cliente_id", id.String()).Msg("Cliente no encontrado para actualizar")
		return nil, fmt.Errorf("cliente not found: %w", err)
	}

	// Actualizar campos no vacíos
	if req.Nombre != "" {
		cliente.Nombre = req.Nombre
	}
	if req.Email != "" {
		cliente.Email = req.Email
	}
	if req.Telefono != "" {
		cliente.Telefono = req.Telefono
	}
	if req.Empresa != "" {
		cliente.Empresa = req.Empresa
	}

	// Actualizar timestamp
	cliente.UpdatedAt = time.Now()

	// Validar entidad actualizada
	if err := cliente.Validate(); err != nil {
		logger.Error().Err(err).Str("cliente_id", id.String()).Msg("Error validando cliente actualizado")
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Persistir cambios
	if err := s.clienteRepo.Update(ctx, cliente); err != nil {
		logger.Error().Err(err).Str("cliente_id", id.String()).Msg("Error actualizando cliente en BD")
		return nil, fmt.Errorf("error updating cliente: %w", err)
	}

	logger.Info().
		Str("cliente_id", cliente.ID.String()).
		Str("nombre", cliente.Nombre).
		Msg("Cliente actualizado exitosamente")

	return &dto.ClienteResponse{
		ID:       cliente.ID,
		Nombre:   cliente.Nombre,
		Email:    cliente.Email,
		Telefono: cliente.Telefono,
		Empresa:  cliente.Empresa,
	}, nil
}
