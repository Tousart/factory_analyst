package analyst

import (
	"context"
	"errors"
	"fmt"

	"github.com/tousart/factory_analyst/internal/constants/parameter_codes"
	"github.com/tousart/factory_analyst/internal/models"
	adminpb "github.com/tousart/factory_analyst/pkg/api/admin"
	"github.com/tousart/factory_analyst/pkg/api/sensors"
)

// ErrInvalidCellData - некорректный фрагмент данных ячейки: он отбрасывается.
var ErrInvalidCellData = errors.New("invalid cell data")

// AddCellV1 обрабатывает фрагмент данных ячейки: проверяет показатели по допускам модели,
// сохраняет их и пересчитывает статус ячейки по всем её показателям.
func (s *Service) AddCellV1(ctx context.Context, data *sensors.CellData) error {
	if err := validateCellData(data); err != nil {
		return err
	}

	tolerances, err := s.modelTolerances(ctx, data.GetModelId())
	if err != nil {
		return err
	}

	measurements := checkMeasurements(data, tolerances)

	return s.txManager.Do(ctx, func(ctx context.Context) error {
		stored, err := s.analystRepo.GetMeasurementChecks(ctx, data.GetCellId())
		if err != nil {
			return err
		}

		cell := models.Cell{
			ID:      data.GetCellId(),
			BatchID: data.GetBatchId(),
			ModelID: data.GetModelId(),
			Status:  cellStatus(tolerances, mergeChecks(stored, measurements)),
		}

		// Карточка записывается до показателей: на неё ссылается measurements.
		if err := s.analystRepo.UpsertCell(ctx, cell); err != nil {
			return err
		}

		return s.analystRepo.UpsertMeasurements(ctx, cell.ID, measurements)
	})
}

// validateCellData проверяет формат фрагмента данных ячейки.
func validateCellData(data *sensors.CellData) error {
	switch {
	case data.GetCellId() == 0:
		return fmt.Errorf("%w: cell_id is not set", ErrInvalidCellData)
	case data.GetBatchId() == 0:
		return fmt.Errorf("%w: batch_id is not set", ErrInvalidCellData)
	case data.GetModelId() == 0:
		return fmt.Errorf("%w: model_id is not set", ErrInvalidCellData)
	case data.GetSendTime() == nil:
		return fmt.Errorf("%w: send_time is not set", ErrInvalidCellData)
	case len(data.GetMeasurements()) == 0:
		return fmt.Errorf("%w: no measurements", ErrInvalidCellData)
	}

	seen := make(map[sensors.ParameterCode]struct{}, len(data.GetMeasurements()))
	for _, m := range data.GetMeasurements() {
		if _, ok := parameter_codes.ParameterCodeProtoToModel[m.GetCode()]; !ok {
			return fmt.Errorf("%w: unknown parameter code %s", ErrInvalidCellData, m.GetCode())
		}
		if _, ok := seen[m.GetCode()]; ok {
			return fmt.Errorf("%w: duplicate parameter code %s", ErrInvalidCellData, m.GetCode())
		}
		seen[m.GetCode()] = struct{}{}
	}

	return nil
}

// modelTolerances возвращает допуски модели по коду показателя.
func (s *Service) modelTolerances(
	ctx context.Context,
	modelID int64,
) (map[sensors.ParameterCode]*adminpb.GetTolerancesV1Response_Model_Tolerance, error) {
	resp, err := s.adminSrv.GetTolerancesV1(ctx, &adminpb.GetTolerancesV1Request{ModelIds: []int64{modelID}})
	if err != nil {
		return nil, fmt.Errorf("get tolerances: %w", err)
	}

	if len(resp.GetModels()) == 0 {
		return nil, fmt.Errorf("unknown model %d: %w", modelID, ErrInvalidCellData)
	}

	tolerances := resp.GetModels()[0].GetTolerances()

	res := make(map[sensors.ParameterCode]*adminpb.GetTolerancesV1Response_Model_Tolerance, len(tolerances))
	for _, t := range tolerances {
		res[t.GetCode()] = t
	}

	return res, nil
}

// checkMeasurements проверяет показатели фрагмента по допускам модели.
// Показатель без допуска сохраняется с InTolerance = nil.
func checkMeasurements(
	data *sensors.CellData,
	tolerances map[sensors.ParameterCode]*adminpb.GetTolerancesV1Response_Model_Tolerance,
) []models.Measurement {
	measuredAt := data.GetSendTime().AsTime()

	res := make([]models.Measurement, 0, len(data.GetMeasurements()))
	for _, m := range data.GetMeasurements() {
		measurement := models.Measurement{
			Code:       parameter_codes.ParameterCodeProtoToModel[m.GetCode()],
			Value:      m.GetValue(),
			MeasuredAt: measuredAt,
		}

		if t, ok := tolerances[m.GetCode()]; ok {
			inTolerance := (t.MinValue == nil || m.GetValue() >= t.GetMinValue()) &&
				(t.MaxValue == nil || m.GetValue() <= t.GetMaxValue())
			measurement.InTolerance = &inTolerance
		}

		res = append(res, measurement)
	}

	return res
}

// mergeChecks объединяет сохранённые показатели ячейки с показателями фрагмента по тому же правилу,
// что и UpsertMeasurements: брак (false) не перезаписывается, известный результат не заменяется на nil.
func mergeChecks(stored []models.MeasurementCheck, measurements []models.Measurement) []models.MeasurementCheck {
	byCode := make(map[models.ParameterCode]*bool, len(stored)+len(measurements))

	for _, c := range stored {
		byCode[c.Code] = c.InTolerance
	}

	for _, m := range measurements {
		if inTolerance, ok := byCode[m.Code]; ok && inTolerance != nil {
			if m.InTolerance == nil {
				byCode[m.Code] = inTolerance
			} else {
				byCode[m.Code] = new(*inTolerance && *m.InTolerance)
			}
			continue
		}

		byCode[m.Code] = m.InTolerance
	}

	res := make([]models.MeasurementCheck, 0, len(byCode))
	for code, inTolerance := range byCode {
		res = append(res, models.MeasurementCheck{Code: code, InTolerance: inTolerance})
	}

	return res
}

// cellStatus определяет статус ячейки по допускам модели и всем её показателям:
//   - хотя бы один показатель вне допуска - DEFECT;
//   - есть все показатели из допусков, и все в допуске - STANDARD;
//   - иначе NOT_ENOUGH_DATA.
func cellStatus(
	tolerances map[sensors.ParameterCode]*adminpb.GetTolerancesV1Response_Model_Tolerance,
	checks []models.MeasurementCheck,
) models.CellStatus {
	received := make(map[sensors.ParameterCode]struct{}, len(checks))
	for _, c := range checks {
		if c.InTolerance != nil && !*c.InTolerance {
			return models.CellStatusDefect
		}
		received[parameter_codes.ParameterCodeModelToProto[c.Code]] = struct{}{}
	}

	for code := range tolerances {
		if _, ok := received[code]; !ok {
			return models.CellStatusNotEnoughData
		}
	}

	return models.CellStatusStandard
}
