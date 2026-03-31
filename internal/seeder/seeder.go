package seeder

import (
	"fmt"
	"time"

	"my-bill-book-backend/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	seededPassword     = "Password@123"
	openOrdersPerUser  = 5
	totalOrdersPerUser = 50
	menuItemsPerUser   = 24
)

type Summary struct {
	UsersCreated       int
	UsersSkipped       int
	MenuItemsCreated   int
	IngredientsCreated int
	OrdersCreated      int
	OrderItemsCreated  int
}

type restaurantSeed struct {
	BusinessName string
	Email        string
	Phone1       string
	Phone2       *string
	MenuItems    []menuSeed
	Orders       []orderSeed
}

type menuSeed struct {
	Category         string
	Name             string
	ShortDescription string
	Price            float64
	Ingredients      []string
}

type orderSeed struct {
	CustomerName       string
	CustomerNumber     *string
	Status             string
	Items              []orderItemSeed
	DiscountType       *string
	DiscountedAmount   *float64
	DiscountPercentage *float64
}

type orderItemSeed struct {
	MenuIndex int
	Quantity  int
	Comments  *string
}

func Run(db *gorm.DB) (Summary, error) {
	if err := validateRequiredTables(db); err != nil {
		return Summary{}, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(seededPassword), bcrypt.DefaultCost)
	if err != nil {
		return Summary{}, err
	}

	restaurants := buildRestaurantSeeds()
	summary := Summary{}

	for _, restaurant := range restaurants {
		user, created, err := ensureUser(db, restaurant, string(passwordHash))
		if err != nil {
			return Summary{}, err
		}

		if created {
			summary.UsersCreated++
		} else {
			summary.UsersSkipped++
		}

		products, menuCreated, ingredientsCreated, err := seedMenuForUser(db, user.ID, restaurant.MenuItems)
		if err != nil {
			return Summary{}, err
		}
		summary.MenuItemsCreated += menuCreated
		summary.IngredientsCreated += ingredientsCreated

		ordersCreated, orderItemsCreated, err := seedOrdersForUser(db, user.ID, restaurant.Orders, products)
		if err != nil {
			return Summary{}, err
		}
		summary.OrdersCreated += ordersCreated
		summary.OrderItemsCreated += orderItemsCreated
	}

	return summary, nil
}

func validateRequiredTables(db *gorm.DB) error {
	requiredTables := []interface{}{
		&model.User{},
		&model.Product{},
		&model.ProductIngredient{},
		&model.Order{},
		&model.OrderItem{},
	}

	for _, table := range requiredTables {
		if !db.Migrator().HasTable(table) {
			return fmt.Errorf("required table is missing for %T", table)
		}
	}

	return nil
}

func ensureUser(db *gorm.DB, restaurant restaurantSeed, passwordHash string) (model.User, bool, error) {
	var user model.User
	err := db.Where("email = ?", restaurant.Email).First(&user).Error
	if err == nil {
		return user, false, nil
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return model.User{}, false, err
	}

	now := time.Now().UTC()
	user = model.User{
		BusinessName: restaurant.BusinessName,
		Email:        restaurant.Email,
		PhoneNumber1: restaurant.Phone1,
		PhoneNumber2: restaurant.Phone2,
		Password:     passwordHash,
		CreatedAt:    &now,
		UpdatedAt:    &now,
	}

	if err := db.Create(&user).Error; err != nil {
		return model.User{}, false, err
	}

	return user, true, nil
}

func seedMenuForUser(db *gorm.DB, userID uint, menuItems []menuSeed) ([]model.Product, int, int, error) {
	now := time.Now().UTC()
	createdProducts := make([]model.Product, 0, len(menuItems))
	menuCreated := 0
	ingredientsCreated := 0

	for _, item := range menuItems {
		category := item.Category
		product := model.Product{
			UserID:           userID,
			Category:         &category,
			Name:             item.Name,
			ShortDescription: item.ShortDescription,
			Price:            item.Price,
			CreatedAt:        &now,
			UpdatedAt:        &now,
		}

		if err := db.Create(&product).Error; err != nil {
			return nil, 0, 0, err
		}
		menuCreated++
		createdProducts = append(createdProducts, product)

		ingredientRows := make([]model.ProductIngredient, 0, len(item.Ingredients))
		for _, ingredient := range item.Ingredients {
			ingredientRows = append(ingredientRows, model.ProductIngredient{
				ProductID: product.ID,
				Name:      ingredient,
				CreatedAt: &now,
				UpdatedAt: &now,
			})
		}

		if len(ingredientRows) > 0 {
			if err := db.Create(&ingredientRows).Error; err != nil {
				return nil, 0, 0, err
			}
			ingredientsCreated += len(ingredientRows)
		}
	}

	return createdProducts, menuCreated, ingredientsCreated, nil
}

func seedOrdersForUser(db *gorm.DB, userID uint, orders []orderSeed, products []model.Product) (int, int, error) {
	now := time.Now().UTC()
	ordersCreated := 0
	orderItemsCreated := 0
	hasDiscountColumns := db.Migrator().HasColumn(&model.Order{}, "discount_type") &&
		db.Migrator().HasColumn(&model.Order{}, "discounted_amount") &&
		db.Migrator().HasColumn(&model.Order{}, "discount_percentage")

	for _, orderSeed := range orders {
		customerName := orderSeed.CustomerName
		order := model.Order{
			UserID:         userID,
			CustomerName:   &customerName,
			CustomerNumber: orderSeed.CustomerNumber,
			Status:         orderSeed.Status,
			CreatedAt:      &now,
			UpdatedAt:      &now,
		}

		if hasDiscountColumns {
			order.DiscountType = orderSeed.DiscountType
			order.DiscountedAmount = orderSeed.DiscountedAmount
			order.DiscountPercentage = orderSeed.DiscountPercentage
		}

		total := 0.0
		orderItems := make([]model.OrderItem, 0, len(orderSeed.Items))
		for _, item := range orderSeed.Items {
			product := products[item.MenuIndex]
			itemTotal := product.Price * float64(item.Quantity)
			orderItems = append(orderItems, model.OrderItem{
				ProductID:               product.ID,
				ProductCategorySnapshot: product.Category,
				ProductNameSnapshot:     product.Name,
				ProductPriceSnapshot:    product.Price,
				Quantity:                item.Quantity,
				Comments:                item.Comments,
				TotalPrice:              itemTotal,
				CreatedAt:               &now,
				UpdatedAt:               &now,
			})
			total += itemTotal
		}

		if hasDiscountColumns && orderSeed.DiscountType != nil {
			switch *orderSeed.DiscountType {
			case "FIXED_AMOUNT", "PERCENTAGE":
				if orderSeed.DiscountedAmount != nil {
					total -= *orderSeed.DiscountedAmount
				}
			}
		}
		if total < 0 {
			total = 0
		}
		order.GrandTotal = total

		if err := db.Create(&order).Error; err != nil {
			return 0, 0, err
		}
		ordersCreated++

		for index := range orderItems {
			orderItems[index].OrderID = order.ID
		}

		if len(orderItems) > 0 {
			if err := db.Create(&orderItems).Error; err != nil {
				return 0, 0, err
			}
			orderItemsCreated += len(orderItems)
		}
	}

	return ordersCreated, orderItemsCreated, nil
}

func buildRestaurantSeeds() []restaurantSeed {
	spicePhone2 := "919876543201"
	tandoorPhone2 := "919834561278"

	return []restaurantSeed{
		{
			BusinessName: "Spice Route Kitchen",
			Email:        "owner@spiceroutekitchen.com",
			Phone1:       "919876543210",
			Phone2:       &spicePhone2,
			MenuItems:    buildMenuSeeds(0),
			Orders:       buildOrderSeeds(0),
		},
		{
			BusinessName: "Tandoor Tales Bistro",
			Email:        "hello@tandoortalesbistro.com",
			Phone1:       "919812345678",
			Phone2:       &tandoorPhone2,
			MenuItems:    buildMenuSeeds(1),
			Orders:       buildOrderSeeds(1),
		},
	}
}

func buildMenuSeeds(offset int) []menuSeed {
	categories := []string{
		"North Indian", "South Indian", "Chinese", "Tandoor", "Breads", "Beverages",
		"Desserts", "Starters", "Rice Bowls", "Chef Specials", "Main Course", "Asian",
	}

	names := []string{
		"Paneer Butter Masala", "Dal Tadka", "Veg Hakka Noodles", "Chicken Tikka",
		"Butter Naan", "Masala Kulcha", "Lime Soda", "Cold Coffee",
		"Gulab Jamun", "Brownie Sundae", "Crispy Corn", "Spring Rolls",
		"Jeera Rice", "Veg Biryani", "Malai Kofta", "Kadhai Paneer",
		"Chilli Paneer", "Tandoori Roti", "Mojito", "Mango Shake",
		"Hot and Sour Soup", "Manchow Soup", "Dal Makhani", "Stuffed Mushroom",
	}

	descriptions := []string{
		"Rich gravy finished with aromatic spices",
		"Wok tossed with vegetables and house sauces",
		"Slow cooked and served hot",
		"Freshly prepared for daily service",
		"Crispy outside and soft inside",
		"Refreshing and balanced in flavor",
	}

	ingredientSets := [][]string{
		{"Paneer", "Tomato", "Butter", "Cream"},
		{"Onion", "Tomato", "Garlic", "Spices"},
		{"Noodles", "Cabbage", "Carrot", "Sauce"},
		{"Chicken", "Yogurt", "Spices"},
		{"Flour", "Butter", "Yeast"},
		{"Lime", "Sugar", "Soda"},
		{"Milk solids", "Sugar syrup"},
		{"Corn", "Capsicum", "Spices"},
		{"Rice", "Cumin", "Butter"},
		{"Mushroom", "Cheese", "Herbs"},
	}

	menuItems := make([]menuSeed, 0, menuItemsPerUser)
	for i := 0; i < menuItemsPerUser; i++ {
		name := names[(i+offset*3)%len(names)]
		category := categories[(i+offset)%len(categories)]
		description := descriptions[(i+offset)%len(descriptions)]
		ingredients := ingredientSets[(i+offset)%len(ingredientSets)]
		price := 90 + float64(((i+offset*5)%14)*35)

		menuItems = append(menuItems, menuSeed{
			Category:         category,
			Name:             fmt.Sprintf("%s %d", name, i+1),
			ShortDescription: description,
			Price:            price,
			Ingredients:      ingredients,
		})
	}

	return menuItems
}

func buildOrderSeeds(offset int) []orderSeed {
	firstNames := []string{"Rahul", "Priya", "Aman", "Neha", "Rohit", "Sneha", "Karan", "Isha", "Vivek", "Ananya"}
	lastNames := []string{"Sharma", "Mehta", "Verma", "Kapoor", "Gupta", "Arora", "Jain", "Batra", "Malhotra", "Singh"}
	comments := []*string{
		nil,
		stringPtr("Less spicy"),
		stringPtr("Extra butter"),
		stringPtr("No onion"),
		stringPtr("Serve hot"),
	}

	fixedType := "FIXED_AMOUNT"
	percentageType := "PERCENTAGE"

	orders := make([]orderSeed, 0, totalOrdersPerUser)
	for i := 0; i < totalOrdersPerUser; i++ {
		status := "COMPLETED"
		if i < openOrdersPerUser {
			status = "OPEN"
		}

		customerName := fmt.Sprintf("%s %s", firstNames[(i+offset)%len(firstNames)], lastNames[(i+offset*2)%len(lastNames)])
		customerNumber := stringPtr(fmt.Sprintf("98%08d", (offset*1000)+i+100))
		itemCount := 1 + ((i + offset) % 3)
		items := make([]orderItemSeed, 0, itemCount)
		for j := 0; j < itemCount; j++ {
			items = append(items, orderItemSeed{
				MenuIndex: (i*3 + j + offset) % menuItemsPerUser,
				Quantity:  1 + ((i + j) % 3),
				Comments:  comments[(i+j+offset)%len(comments)],
			})
		}

		order := orderSeed{
			CustomerName:   customerName,
			CustomerNumber: customerNumber,
			Status:         status,
			Items:          items,
		}

		if status == "COMPLETED" {
			if i%10 == 0 {
				discount := 50.0
				order.DiscountType = &fixedType
				order.DiscountedAmount = &discount
			} else if i%9 == 0 {
				discountPct := 10.0
				discountAmt := 42.0
				order.DiscountType = &percentageType
				order.DiscountPercentage = &discountPct
				order.DiscountedAmount = &discountAmt
			}
		}

		orders = append(orders, order)
	}

	return orders
}

func stringPtr(value string) *string {
	return &value
}
