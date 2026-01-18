package mobilelegend

import (
	dto "github.com/srv-api/product/dto"
)

func (s *topupService) MobileLegend(req dto.MobileLegendRequest) (dto.MobileLegendResponse, error) {
	return s.Repo.MobileLegend(req)
}
