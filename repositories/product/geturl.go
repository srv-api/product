package product

import (
	dto "github.com/srv-api/product/dto"
	"github.com/srv-api/product/entity"
)

func (u *productRepository) GetUrl(req dto.ProductRequest) (dto.UrlResponse, error) {
	var existingUser entity.Product

	if err := u.DB.Where("merchant_id = ?", req.MerchantID).Find(&existingUser).Error; err != nil {
		return dto.UrlResponse{}, err
	}

	resp := dto.UrlResponse{
		MerchantID: "https://cashpay.co.id/menu?merchant_id=" + existingUser.MerchantID,
	}

	return resp, nil
}
