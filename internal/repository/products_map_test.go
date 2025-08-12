package repository

import (
	"app/internal"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewProductsMap(t *testing.T) {
	t.Run("should create ProductsMap with nil database", func(t *testing.T) {
		// Act
		repo := NewProductsMap(nil)

		// Assert
		assert.NotNil(t, repo)
		assert.NotNil(t, repo.db)
		assert.Empty(t, repo.db)
	})

	t.Run("should create ProductsMap with provided database", func(t *testing.T) {
		// Arrange
		db := map[int]internal.Product{
			1: {
				Id: 1,
				ProductAttributes: internal.ProductAttributes{
					Description: "Product 1",
					Price:       10.99,
					SellerId:    1,
				},
			},
		}

		// Act
		repo := NewProductsMap(db)

		// Assert
		assert.NotNil(t, repo)
		assert.Equal(t, db, repo.db)
		assert.Len(t, repo.db, 1)
	})
}

func TestProductsMap_SearchProducts(t *testing.T) {
	// Setup test data
	testProducts := map[int]internal.Product{
		1: {
			Id: 1,
			ProductAttributes: internal.ProductAttributes{
				Description: "Laptop",
				Price:       999.99,
				SellerId:    101,
			},
		},
		2: {
			Id: 2,
			ProductAttributes: internal.ProductAttributes{
				Description: "Mouse",
				Price:       25.50,
				SellerId:    102,
			},
		},
		3: {
			Id: 3,
			ProductAttributes: internal.ProductAttributes{
				Description: "Keyboard",
				Price:       75.00,
				SellerId:    101,
			},
		},
	}

	t.Run("should return all products when no filter is applied", func(t *testing.T) {
		// Arrange
		repo := NewProductsMap(testProducts)
		query := internal.ProductQuery{}

		// Act
		result, err := repo.SearchProducts(query)

		// Assert
		assert.NoError(t, err)
		assert.Len(t, result, 3)
		assert.Equal(t, testProducts, result)
	})

	t.Run("should return specific product when searching by ID", func(t *testing.T) {
		// Arrange
		repo := NewProductsMap(testProducts)
		query := internal.ProductQuery{Id: 2}

		// Act
		result, err := repo.SearchProducts(query)

		// Assert
		assert.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Contains(t, result, 2)
		assert.Equal(t, testProducts[2], result[2])
	})

	t.Run("should return empty result when searching for non-existent ID", func(t *testing.T) {
		// Arrange
		repo := NewProductsMap(testProducts)
		query := internal.ProductQuery{Id: 999}

		// Act
		result, err := repo.SearchProducts(query)

		// Assert
		assert.NoError(t, err)
		assert.Empty(t, result)
	})

	t.Run("should return all products when ID is 0 or negative", func(t *testing.T) {
		// Arrange
		repo := NewProductsMap(testProducts)

		testCases := []struct {
			name string
			id   int
		}{
			{"ID is 0", 0},
			{"ID is negative", -1},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				query := internal.ProductQuery{Id: tc.id}

				// Act
				result, err := repo.SearchProducts(query)

				// Assert
				assert.NoError(t, err)
				assert.Len(t, result, 3)
				assert.Equal(t, testProducts, result)
			})
		}
	})

	t.Run("should work with empty database", func(t *testing.T) {
		// Arrange
		repo := NewProductsMap(nil)
		query := internal.ProductQuery{}

		// Act
		result, err := repo.SearchProducts(query)

		// Assert
		assert.NoError(t, err)
		assert.Empty(t, result)
	})

	t.Run("should work with empty database when searching by ID", func(t *testing.T) {
		// Arrange
		repo := NewProductsMap(nil)
		query := internal.ProductQuery{Id: 1}

		// Act
		result, err := repo.SearchProducts(query)

		// Assert
		assert.NoError(t, err)
		assert.Empty(t, result)
	})
}

func TestProductsMap_SearchProducts_Integration(t *testing.T) {
	t.Run("should maintain data integrity across multiple searches", func(t *testing.T) {
		// Arrange
		testProducts := map[int]internal.Product{
			1: {
				Id: 1,
				ProductAttributes: internal.ProductAttributes{
					Description: "Product A",
					Price:       100.00,
					SellerId:    1,
				},
			},
			2: {
				Id: 2,
				ProductAttributes: internal.ProductAttributes{
					Description: "Product B",
					Price:       200.00,
					SellerId:    2,
				},
			},
		}
		repo := NewProductsMap(testProducts)

		// Act & Assert - First search
		result1, err := repo.SearchProducts(internal.ProductQuery{Id: 1})
		assert.NoError(t, err)
		assert.Len(t, result1, 1)

		// Act & Assert - Second search should not affect first result
		result2, err := repo.SearchProducts(internal.ProductQuery{Id: 2})
		assert.NoError(t, err)
		assert.Len(t, result2, 1)

		// Act & Assert - All products search
		resultAll, err := repo.SearchProducts(internal.ProductQuery{})
		assert.NoError(t, err)
		assert.Len(t, resultAll, 2)

		// Verify original data is unchanged
		assert.Equal(t, testProducts, repo.db)
	})
}
