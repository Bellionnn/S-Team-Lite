package handlers

import (
	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"
	"time"
)

// effectiveGamePrice mengembalikan harga yang dibayar pelanggan untuk suatu
// game pada waktu now.
// Aturan prioritas (diskon TIDAK ditumpuk, hanya satu lapis berlaku):
//  1. Seasonal Sale aktif yang mencakup game -> harga setelah diskon promosi
//  2. Harga diskon reguler (discount_price) bila lebih rendah dari harga dasar
//  3. Harga dasar (price)
//
// Game gratis selalu harga 0. Diskon tidak pernah menghasilkan harga negatif.
func effectiveGamePrice(game *models.Game, now time.Time) uint64 {
	if game == nil || game.IsFree {
		return 0
	}
	base := game.Price
	if sale, price := seasonalSalePriceForGame(game, now); sale != nil {
		return price
	}
	if game.DiscountPrice > 0 && game.DiscountPrice < base {
		return game.DiscountPrice
	}
	return base
}

// seasonalSalePriceForGame mencari promosi musiman aktif yang berlaku untuk
// game dan mengembalikan promosi beserta harga setelah diskon. Jika beberapa
// promosi aktif mencakup game yang sama, dipilih promosi yang menghasilkan
// harga terendah (untuk pembeli), tie-break ID terkecil. Hanya satu promosi
// yang berlaku pada satu waktu; tidak ada penumpukan diskon.
func seasonalSalePriceForGame(game *models.Game, now time.Time) (*models.SeasonalSale, uint64) {
	if game == nil || game.IsFree {
		return nil, 0
	}
	var saleIDs []uint
	if err := database.DB.Table("seasonal_sale_games").
		Where("game_id = ?", game.ID).Pluck("seasonal_sale_id", &saleIDs).Error; err != nil {
		return nil, 0
	}
	if len(saleIDs) == 0 {
		return nil, 0
	}
	var sales []models.SeasonalSale
	if err := database.DB.Where("id IN ? AND status = ? AND starts_at <= ? AND ends_at >= ?",
		saleIDs, models.SeasonalSaleStatusPublished, now, now).Order("id ASC").Find(&sales).Error; err != nil {
		return nil, 0
	}
	if len(sales) == 0 {
		return nil, 0
	}
	base := game.Price
	var best *models.SeasonalSale
	var bestPrice uint64
	for i := range sales {
		s := &sales[i]
		price := salePrice(base, s)
		if best == nil || price < bestPrice {
			best = s
			bestPrice = price
		}
	}
	return best, bestPrice
}

// salePrice menghitung harga game setelah diskon promosi musiman s.
// Perhitungan persentase dilakukan tanpa overflow dan hasil selalu berada
// pada rentang [0, base], termasuk saat data diskon tidak valid.
func salePrice(base uint64, s *models.SeasonalSale) uint64 {
	if s == nil || base == 0 {
		return base
	}
	price := base
	switch s.DiscountType {
	case string(models.SeasonalSaleDiscountTypePercentage):
		value := s.DiscountValue
		if value > 100 {
			value = 100
		}
		discount := (base/100)*value + ((base%100)*value)/100
		if s.MaxDiscountAmount > 0 && discount > s.MaxDiscountAmount {
			discount = s.MaxDiscountAmount
		}
		if discount > base {
			discount = base
		}
		price = base - discount
	case string(models.SeasonalSaleDiscountTypeFixed):
		discount := s.DiscountValue
		if discount > base {
			discount = base
		}
		price = base - discount
	}
	return price
}

// activeSeasonalSalesForGames mengembalikan peta gameID -> promosi musiman
// aktif yang paling menguntungkan pembeli, untuk label dan harga katalog.
func activeSeasonalSalesForGames(now time.Time, gameIDs []uint) (map[uint]models.SeasonalSale, error) {
	result := make(map[uint]models.SeasonalSale)
	if len(gameIDs) == 0 {
		return result, nil
	}
	var sales []models.SeasonalSale
	if err := database.DB.Where("status = ? AND starts_at <= ? AND ends_at >= ?",
		models.SeasonalSaleStatusPublished, now, now).Order("id ASC").Find(&sales).Error; err != nil {
		return nil, err
	}
	if len(sales) == 0 {
		return result, nil
	}
	saleIDs := make([]uint, 0, len(sales))
	saleByID := make(map[uint]models.SeasonalSale, len(sales))
	for _, s := range sales {
		saleIDs = append(saleIDs, s.ID)
		saleByID[s.ID] = s
	}
	var links []struct {
		SeasonalSaleID uint
		GameID         uint
	}
	if err := database.DB.Table("seasonal_sale_games").
		Where("seasonal_sale_id IN ?", saleIDs).
		Where("game_id IN ?", gameIDs).
		Order("seasonal_sale_id ASC").
		Find(&links).Error; err != nil {
		return nil, err
	}
	priceByGame := make(map[uint]struct {
		Price         uint64
		DiscountPrice uint64
		IsFree        bool
	})
	for _, link := range links {
		if _, ok := priceByGame[link.GameID]; ok {
			continue
		}
		var g models.Game
		if err := database.DB.Select("id", "price", "discount_price", "is_free").First(&g, link.GameID).Error; err != nil {
			continue
		}
		priceByGame[link.GameID] = struct {
			Price         uint64
			DiscountPrice uint64
			IsFree        bool
		}{Price: g.Price, DiscountPrice: g.DiscountPrice, IsFree: g.IsFree}
	}
	bestPrice := make(map[uint]uint64)
	for _, link := range links {
		info := priceByGame[link.GameID]
		if info.IsFree {
			continue
		}
		s := saleByID[link.SeasonalSaleID]
		price := salePrice(info.Price, &s)
		if cur, ok := bestPrice[link.GameID]; !ok || price < cur {
			bestPrice[link.GameID] = price
			result[link.GameID] = s
		}
	}
	return result, nil
}

// attachGamePricing mengisi kolom harga efektif dan info seasonal sale pada
// setiap game agar katalog/detail menampilkan harga yang konsisten dengan
// backend checkout. Diskon reguler dan seasonal sale tidak ditumpuk.
func attachGamePricing(games []models.Game, now time.Time) {
	if len(games) == 0 {
		return
	}
	gameIDs := make([]uint, 0, len(games))
	for i := range games {
		gameIDs = append(gameIDs, games[i].ID)
	}
	sales, err := activeSeasonalSalesForGames(now, gameIDs)
	if err != nil {
		sales = map[uint]models.SeasonalSale{}
	}
	for i := range games {
		g := &games[i]
		g.BasePrice = g.Price
		g.EffectivePrice = g.Price
		g.SaleDiscountAmount = 0
		g.SaleDiscountType = ""
		g.SeasonalSaleID = nil
		g.SeasonalSaleSlug = ""
		g.SeasonalSaleName = ""
		if g.IsFree {
			g.EffectivePrice = 0
			g.BasePrice = 0
			continue
		}
		if g.Price == 0 {
			g.EffectivePrice = 0
			continue
		}
		price := g.Price
		if sale, ok := sales[g.ID]; ok {
			price = salePrice(g.Price, &sale)
			g.SaleDiscountAmount = g.Price - price
			g.SaleDiscountType = sale.DiscountType
			saleCopy := sale
			g.SeasonalSaleID = &saleCopy.ID
			g.SeasonalSaleSlug = saleCopy.Slug
			g.SeasonalSaleName = saleCopy.Name
		} else if g.DiscountPrice > 0 && g.DiscountPrice < g.Price {
			price = g.DiscountPrice
		}
		g.EffectivePrice = price
	}
}
