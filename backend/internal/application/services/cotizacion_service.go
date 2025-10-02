package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/mvial/dvhpro-backend/internal/adapters/logger"
	"github.com/mvial/dvhpro-backend/internal/application/dto"
	"github.com/mvial/dvhpro-backend/internal/domain/entities"
	domainServices "github.com/mvial/dvhpro-backend/internal/domain/services"
	"github.com/mvial/dvhpro-backend/internal/ports/repositories"
)

type CotizacionService struct {
	cotizacionRepo repositories.CotizacionRepository
	precioRepo     repositories.PrecioRepository
	clienteRepo    repositories.ClienteRepository
	calculadora    *domainServices.CalculadoraCostos
}

func NewCotizacionService(
	cotizacionRepo repositories.CotizacionRepository,
	precioRepo repositories.PrecioRepository,
	clienteRepo repositories.ClienteRepository,
) *CotizacionService {
	return &CotizacionService{
		cotizacionRepo: cotizacionRepo,
		precioRepo:     precioRepo,
		clienteRepo:    clienteRepo,
		calculadora:    domainServices.NewCalculadoraCostos(),
	}
}

func (s *CotizacionService) CrearCotizacion(ctx context.Context, req dto.CreateCotizacionRequest) (*dto.CotizacionResponse, error) {
	logger.Info().
		Str("cliente_id", req.ClienteID.String()).
		Int("ancho_mm", req.AnchoMM).
		Int("alto_mm", req.AltoMM).
		Msg("Creando nueva cotización")

	// 1. Validar que cliente existe
	cliente, err := s.clienteRepo.GetByID(ctx, req.ClienteID)
	if err != nil {
		logger.Error().Err(err).Str("cliente_id", req.ClienteID.String()).Msg("Cliente no encontrado")
		return nil, fmt.Errorf("cliente no encontrado: %w", err)
	}

	// 2. Obtener materiales
	vidrio1, err := s.precioRepo.GetVidrioByID(ctx, req.Vidrio1ID)
	if err != nil {
		return nil, fmt.Errorf("vidrio 1 no encontrado: %w", err)
	}

	vidrio2, err := s.precioRepo.GetVidrioByID(ctx, req.Vidrio2ID)
	if err != nil {
		return nil, fmt.Errorf("vidrio 2 no encontrado: %w", err)
	}

	separador, err := s.precioRepo.GetSeparadorByID(ctx, req.SeparadorID)
	if err != nil {
		return nil, fmt.Errorf("separador no encontrado: %w", err)
	}

	pulido, err := s.precioRepo.GetPulidoByID(ctx, req.PulidoID)
	if err != nil {
		return nil, fmt.Errorf("pulido no encontrado: %w", err)
	}

	selloPrimario, err := s.precioRepo.GetSelloByID(ctx, req.SelloPrimarioID)
	if err != nil {
		return nil, fmt.Errorf("sello primario no encontrado: %w", err)
	}

	selloSecundario, err := s.precioRepo.GetSelloByID(ctx, req.SelloSecundarioID)
	if err != nil {
		return nil, fmt.Errorf("sello secundario no encontrado: %w", err)
	}

	// 3. Validar que todos los materiales estén activos
	if !vidrio1.Activo || !vidrio2.Activo || !separador.Activo ||
		!pulido.Activo || !selloPrimario.Activo || !selloSecundario.Activo {
		return nil, fmt.Errorf("uno o más materiales seleccionados no están activos")
	}

	// 4. Calcular cotización usando domain service
	dimensiones, materiales, resumen, err := s.calculadora.CalcularCotizacion(
		req.AnchoMM, req.AltoMM,
		vidrio1, vidrio2, separador, pulido, selloPrimario, selloSecundario,
	)
	if err != nil {
		return nil, fmt.Errorf("error calculando cotización: %w", err)
	}

	// 5. Crear entity de cotización
	cotizacion := entities.NewCotizacion(
		req.ClienteID,
		dimensiones,
		materiales,
		resumen,
		req.Notas,
	)

	// 6. Persistir
	if err := s.cotizacionRepo.Create(ctx, cotizacion); err != nil {
		logger.Error().Err(err).Str("cotizacion_id", cotizacion.ID.String()).Msg("Error guardando cotización en BD")
		return nil, fmt.Errorf("error guardando cotización: %w", err)
	}

	logger.Info().
		Str("cotizacion_id", cotizacion.ID.String()).
		Str("numero_cotizacion", cotizacion.NumeroCotizacion).
		Str("total", cotizacion.ResumenCostos.Total.String()).
		Msg("Cotización creada exitosamente")

	// 7. Retornar DTO
	return s.toDTO(cotizacion, cliente), nil
}

func (s *CotizacionService) ObtenerCotizacion(ctx context.Context, id uuid.UUID) (*dto.CotizacionResponse, error) {
	logger.Debug().Str("cotizacion_id", id.String()).Msg("Obteniendo cotización por ID")

	cotizacion, err := s.cotizacionRepo.GetByID(ctx, id)
	if err != nil {
		logger.Error().Err(err).Str("cotizacion_id", id.String()).Msg("Cotización no encontrada")
		return nil, fmt.Errorf("cotización no encontrada: %w", err)
	}

	cliente, err := s.clienteRepo.GetByID(ctx, cotizacion.ClienteID)
	if err != nil {
		return nil, fmt.Errorf("cliente no encontrado: %w", err)
	}

	return s.toDTO(cotizacion, cliente), nil
}

func (s *CotizacionService) ListarCotizaciones(ctx context.Context, filters repositories.CotizacionFilters) ([]*dto.CotizacionResponse, int, error) {
	logger.Debug().
		Int("limit", filters.Limit).
		Int("offset", filters.Offset).
		Msg("Listando cotizaciones")

	cotizaciones, total, err := s.cotizacionRepo.List(ctx, filters)
	if err != nil {
		logger.Error().Err(err).Msg("Error listando cotizaciones")
		return nil, 0, fmt.Errorf("error listando cotizaciones: %w", err)
	}

	var result []*dto.CotizacionResponse
	for _, cot := range cotizaciones {
		cliente, err := s.clienteRepo.GetByID(ctx, cot.ClienteID)
		if err != nil {
			// Si no se encuentra el cliente, continuar con los demás
			continue
		}
		result = append(result, s.toDTO(cot, cliente))
	}

	logger.Info().Int("total", total).Int("returned", len(result)).Msg("Cotizaciones listadas exitosamente")

	return result, total, nil
}

func (s *CotizacionService) toDTO(cotizacion *entities.Cotizacion, cliente *entities.Cliente) *dto.CotizacionResponse {
	// Convertir items de costos
	var itemsDTO []dto.CostoItemDTO
	for _, item := range cotizacion.ResumenCostos.Items {
		itemsDTO = append(itemsDTO, dto.CostoItemDTO{
			Concepto: item.Concepto,
			Cantidad: item.Cantidad.String(),
			Unidad:   item.Unidad,
			Precio:   item.Precio.String(),
			Total:    item.Total.String(),
		})
	}

	return &dto.CotizacionResponse{
		ID:               cotizacion.ID,
		NumeroCotizacion: cotizacion.NumeroCotizacion,
		Cliente: dto.ClienteResponse{
			ID:       cliente.ID,
			Nombre:   cliente.Nombre,
			Email:    cliente.Email,
			Telefono: cliente.Telefono,
			Empresa:  cliente.Empresa,
		},
		Dimensiones: dto.DimensionesDTO{
			AnchoMM:     cotizacion.Dimensiones.AnchoMM,
			AltoMM:      cotizacion.Dimensiones.AltoMM,
			AreaM2:      cotizacion.Dimensiones.AreaM2.String(),
			PerimetroML: cotizacion.Dimensiones.PerimetroML.String(),
		},
		Materiales: dto.MaterialesDTO{
			Vidrio1: dto.MaterialDTO{
				ID:          cotizacion.Materiales.Vidrio1.ID,
				Descripcion: cotizacion.Materiales.Vidrio1.Descripcion,
				Precio:      cotizacion.Materiales.Vidrio1.Precio.String(),
			},
			Vidrio2: dto.MaterialDTO{
				ID:          cotizacion.Materiales.Vidrio2.ID,
				Descripcion: cotizacion.Materiales.Vidrio2.Descripcion,
				Precio:      cotizacion.Materiales.Vidrio2.Precio.String(),
			},
			Separador: dto.MaterialDTO{
				ID:          cotizacion.Materiales.Separador.ID,
				Descripcion: cotizacion.Materiales.Separador.Descripcion,
				Precio:      cotizacion.Materiales.Separador.Precio.String(),
			},
			Pulido: dto.MaterialDTO{
				ID:          cotizacion.Materiales.Pulido.ID,
				Descripcion: cotizacion.Materiales.Pulido.Descripcion,
				Precio:      cotizacion.Materiales.Pulido.Precio.String(),
			},
			SelloPrimario: dto.MaterialDTO{
				ID:          cotizacion.Materiales.SelloPrimario.ID,
				Descripcion: cotizacion.Materiales.SelloPrimario.Descripcion,
				Precio:      cotizacion.Materiales.SelloPrimario.Precio.String(),
			},
			SelloSecundario: dto.MaterialDTO{
				ID:          cotizacion.Materiales.SelloSecundario.ID,
				Descripcion: cotizacion.Materiales.SelloSecundario.Descripcion,
				Precio:      cotizacion.Materiales.SelloSecundario.Precio.String(),
			},
		},
		Costos: dto.ResumenCostosDTO{
			Items: itemsDTO,
			Total: cotizacion.ResumenCostos.Total.String(),
		},
		Estado:    string(cotizacion.Estado),
		Notas:     cotizacion.Notas,
		CreatedAt: cotizacion.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: cotizacion.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
