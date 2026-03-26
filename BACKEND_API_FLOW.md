# My Bill Book: Backend Product and API Flow

## Purpose
My Bill Book is a small restaurant POS application for a single business account per tenant.

The backend will support three main business capabilities:

1. Business authentication and profile management
2. Menu management for dishes/items offered by the business
3. Order creation, billing, history, and filtering

This document explains the product flow from a backend engineer's perspective: what the system does, why each capability exists, what data needs to be stored, what rules must be enforced, and what API surface is likely needed.

## Core Product Model
This is a multi-tenant system where each business sees only its own data.

Primary domain entities:

1. `Business`
2. `BusinessSession` or auth token/session
3. `MenuItem`
4. `Order`
5. `OrderItem`

Tenant boundary:

- Every `MenuItem` belongs to exactly one `Business`
- Every `Order` belongs to exactly one `Business`
- Every `OrderItem` belongs to one `Order`
- A business must never be able to read or mutate another business's menu or orders

## High-Level Business Flow

### 1. Business Onboarding
A restaurant/business signs up once with its identity and login credentials.

The purpose of this flow:

- establish a tenant record
- provide login credentials
- store a small business profile

After sign-up, the business can sign in later and manage its own menu and orders.

### 2. Menu Setup
Once authenticated, the business defines the dishes/products it offers.

The purpose of this flow:

- create a reusable catalog of items that can later be added to orders
- attach category, images, pricing, and ingredients to each menu item

Orders depend on menu items existing first.

### 3. Order Lifecycle
The business creates customer orders using existing menu items.

Order lifecycle:

1. New order starts as `OPEN`
2. Items can be added or updated while order is `OPEN`
3. Billing finalizes the order and marks it `COMPLETED`
4. Once `COMPLETED`, the order becomes immutable

Important product rule:

- the UI allows an order form to be closed without billing, but the order should still exist as `OPEN` so it can be resumed later

This means the backend must support saving open orders before billing is completed.

## Domain Details

### Business
Fields currently required by product rules:

- `id`
- `businessName`
- `email`
- `passwordHash`
- `contactNumbers`
- `businessImageUrl` or uploaded asset reference, optional
- `createdAt`
- `updatedAt`

Rules:

- `businessName` is required
- `businessName` max length: `255`
- `businessName` may contain letters, numbers, and spaces only
- `email` is required
- `email` must be valid
- `email` must be unique system-wide
- at least one contact number is required
- maximum two contact numbers
- each contact number is exactly 10 digits
- country prefix is currently fixed in UI as `+91`, so backend can store either:
  - just the 10-digit national number, or
  - normalized full number with country code
- password must meet policy:
  - minimum 8 characters
  - at least 1 uppercase
  - at least 1 lowercase
  - at least 1 special character

Backend recommendation:

- never store raw password
- store `passwordHash`
- normalize email to lowercase before uniqueness checks

### Menu Item
Each menu item is a dish/product sold by the restaurant.

Fields:

- `id`
- `businessId`
- `category`
- `images`
- `itemName`
- `shortDescription`
- `ingredients`
- `price`
- `createdAt`
- `updatedAt`

Categories currently expected:

- `Starter`
- `Indian`
- `Chinese`
- `Tandoor`
- `Continental`
- `Asian`
- `Breads`

Rules:

- category is required
- category must be one of the allowed values above
- at least one image is required
- maximum 5 images
- first image is the thumbnail/default display image
- `itemName` is required
- `shortDescription` is required
- `ingredients` is an array of strings
- `price` is required
- `price` must be numeric
- `price` cannot be negative

Image handling recommendation:

- backend should not store base64 in database long-term
- use file/object storage
- persist image metadata plus storage URL/path

### Order
An order belongs to one business and contains one or more `OrderItem`s.

Fields:

- `id`
- `businessId`
- `customerName`
- `customerMobile`, optional
- `status`
- `items`
- `createdAt`
- `updatedAt`
- `completedAt`, nullable

Allowed statuses:

- `OPEN`
- `COMPLETED`

Rules:

- `customerName` is required at billing time
- `customerName` max length: `50`
- `customerName` may contain letters, numbers, and spaces only
- `customerMobile` is optional
- if present, it must be exactly 10 digits
- order must contain at least one item at billing time
- once order is `COMPLETED`, it cannot be modified

Important backend behavior:

- for `OPEN` orders, partial/draft-like data may exist
- validation is stricter when marking an order as `COMPLETED`

### Order Item
Each item inside an order should be stored as a snapshot, not just a menu reference.

Minimum fields:

- `id`
- `orderId`
- `menuItemId`
- `itemNameSnapshot`
- `unitPriceSnapshot`
- `quantity`
- `comments`, optional

Why snapshot item name and price:

- menu item name or price may change later
- historical bills should remain accurate

Rules:

- `menuItemId` required at billing time
- `quantity` required at billing time
- `quantity` must be an integer >= 1
- `comments` optional, max length `100`

## Validation Strategy
The backend should own all critical validation even if the frontend already validates.

Validation groups:

### Auth validation

- business name format
- unique email
- password complexity
- contact number count and format
- image mime/type constraints

### Menu validation

- allowed category
- image count
- required item fields
- numeric price

### Order validation

Two useful validation modes exist:

1. `OPEN` save validation
2. `COMPLETED` billing validation

`OPEN` save validation:

- allow partial order drafts
- still reject clearly invalid data if provided

`COMPLETED` billing validation:

- customer name must be valid
- each line item must have menu item + quantity
- at least one item must exist
- completed order must be frozen after transition

## Recommended Database Model

### businesses

- `id`
- `business_name`
- `email`
- `password_hash`
- `contact_number_1`
- `contact_number_2` nullable
- `business_image_url` nullable
- `created_at`
- `updated_at`

Indexes:

- unique index on `email`

### menu_items

- `id`
- `business_id`
- `category`
- `item_name`
- `short_description`
- `price`
- `created_at`
- `updated_at`

Indexes:

- index on `business_id`
- index on `(business_id, category)`

### menu_item_images

- `id`
- `menu_item_id`
- `storage_url`
- `sort_order`
- `created_at`

### menu_item_ingredients`

Possible normalized table:

- `id`
- `menu_item_id`
- `ingredient`

Alternative:

- store as JSON array in `menu_items`

### orders

- `id`
- `business_id`
- `customer_name`
- `customer_mobile` nullable
- `status`
- `created_at`
- `updated_at`
- `completed_at` nullable

Indexes:

- index on `business_id`
- index on `(business_id, status)`
- index on `(business_id, created_at)`

### order_items

- `id`
- `order_id`
- `menu_item_id`
- `item_name_snapshot`
- `unit_price_snapshot`
- `quantity`
- `comments` nullable

## API Design Approach
A REST API is sufficient for the current scope.

Recommended API groups:

1. Auth APIs
2. Business profile APIs
3. Menu APIs
4. Orders APIs
5. Upload APIs or signed-upload APIs

Estimated backend endpoints: about `13` to `16`, depending on upload/auth style.

## Recommended API Set

### Auth APIs

#### 1. `POST /api/v1/auth/signup`
Creates a business account.

Request:

- business name
- email
- password
- contact numbers
- optional business image reference or upload token

Response:

- business summary
- auth token/session info

#### 2. `POST /api/v1/auth/signin`
Authenticates a business.

Request:

- email
- password

Response:

- auth token/session info
- business summary

#### 3. `POST /api/v1/auth/logout`
Invalidates current session/token if using stateful auth.

#### 4. `GET /api/v1/auth/me`
Returns current authenticated business identity.

### Business Profile APIs

#### 5. `GET /api/v1/business/profile`
Returns current business profile.

#### 6. `PATCH /api/v1/business/profile`
Updates editable business details.

Expected current editable fields:

- business image
- business name
- contact numbers

Email/password update can be separate if needed later.

### Upload APIs

You can do this in one of two ways:

Option A:

- direct multipart upload through backend

Option B:

- signed upload URL for object storage

Recommended endpoints:

#### 7. `POST /api/v1/uploads/image`
Single image upload endpoint, reusable for business image and menu images.

Or:

#### 7. `POST /api/v1/uploads/image/sign`
Returns signed upload config.

### Menu APIs

#### 8. `GET /api/v1/menu-items`
Returns paginated menu items for current business.

Useful query params:

- `page`
- `pageSize`
- `category`
- `search`
- `sortBy`
- `sortOrder`

#### 9. `POST /api/v1/menu-items`
Creates a menu item.

#### 10. `GET /api/v1/menu-items/:id`
Returns one menu item.

#### 11. `PATCH /api/v1/menu-items/:id`
Updates a menu item.

#### 12. `DELETE /api/v1/menu-items/:id`
Deletes a menu item.

### Orders APIs

#### 13. `GET /api/v1/orders`
Returns paginated orders for current business.

Useful query params:

- `page`
- `pageSize`
- `status`
- `fromDate`
- `toDate`
- `search`

#### 14. `POST /api/v1/orders`
Creates a new order.

This should support creating either:

- an `OPEN` order
- a directly `COMPLETED` order if billing immediately

#### 15. `GET /api/v1/orders/:id`
Returns one order with full line items.

#### 16. `PATCH /api/v1/orders/:id`
Updates an existing order.

Rules:

- allowed only while status is `OPEN`
- can add/remove/update line items
- can transition `OPEN -> COMPLETED`
- must reject updates to completed orders

Potential optional endpoint if you prefer explicit state transitions:

#### Optional 17. `POST /api/v1/orders/:id/complete`
Marks an `OPEN` order as `COMPLETED`.

This is cleaner if you want a more explicit state machine.

## Suggested Request/Response Shapes

### Signup Request
```json
{
  "businessName": "Spice Route",
  "email": "owner@spiceroute.com",
  "password": "Pass@123",
  "contactNumbers": ["9876543210", "9123456780"],
  "businessImageUrl": "https://cdn.example.com/business/spice-route.png"
}
```

### Menu Item Create Request
```json
{
  "category": "Indian",
  "images": [
    { "url": "https://cdn.example.com/menu/1.jpg", "sortOrder": 0 },
    { "url": "https://cdn.example.com/menu/2.jpg", "sortOrder": 1 }
  ],
  "itemName": "Paneer Butter Masala",
  "shortDescription": "Paneer cubes in rich tomato gravy.",
  "ingredients": ["Paneer", "Tomato", "Butter", "Cream"],
  "price": 320
}
```

### Order Save Request
```json
{
  "customerName": "Rahul",
  "customerMobile": "9876543210",
  "status": "OPEN",
  "items": [
    {
      "menuItemId": "menu_123",
      "quantity": 2,
      "comments": "Less spicy"
    },
    {
      "menuItemId": "menu_456",
      "quantity": 1,
      "comments": "Extra cheese"
    }
  ]
}
```

### Order Complete Request
```json
{
  "customerName": "Rahul",
  "customerMobile": "9876543210",
  "status": "COMPLETED",
  "items": [
    {
      "menuItemId": "menu_123",
      "quantity": 2,
      "comments": "Less spicy"
    }
  ]
}
```

## State and Lifecycle Rules

### Business

- sign up once
- sign in many times
- can update profile later

### Menu Item

- create
- list
- read detail
- update
- delete

### Order

- create as `OPEN`
- update only while `OPEN`
- complete by billing
- after `COMPLETED`, no edits allowed

This is the most important lifecycle rule in the project.

## Security Requirements

- all business-facing APIs must require authentication except signup/signin
- tenant isolation must be enforced server-side, not by client-supplied businessId alone
- never trust menu item ids without verifying they belong to the authenticated business
- never trust order ids without verifying they belong to the authenticated business
- passwords must be hashed
- rate-limiting on auth endpoints is recommended

## Pagination and Filtering Requirements

The frontend already expects pagination wherever lists grow.

Backend should support pagination for at least:

- menu item list
- order list

Order filtering required:

- by status: `OPEN`, `COMPLETED`
- by created date range

Recommended response structure for list endpoints:
```json
{
  "items": [],
  "pagination": {
    "page": 1,
    "pageSize": 10,
    "totalItems": 42,
    "totalPages": 5
  }
}
```

## Error Handling Recommendation
Use field-aware validation errors where possible.

Recommended validation error shape:
```json
{
  "message": "Validation failed",
  "fieldErrors": {
    "email": "Email is already registered",
    "password": "Password must contain uppercase, lowercase, and special character"
  }
}
```

For nested order item errors, a structure like this is useful:
```json
{
  "message": "Validation failed",
  "fieldErrors": {
    "itemErrors": [
      { "menuItemId": "Select an item" },
      { "quantity": "Quantity must be 1 or more" }
    ]
  }
}
```

## Why the Backend Matters This Way
This product looks simple on the surface, but backend correctness matters for:

1. tenant isolation between businesses
2. menu-to-order consistency
3. historical billing accuracy
4. state transition safety for orders
5. server-side enforcement of validation rules

The most important backend design choice is how orders are modeled:

- orders must support incomplete `OPEN` state
- billing must finalize the order
- completed orders must be immutable
- order items should snapshot item name and price at time of billing/open-save

## Recommended Implementation Order

For backend rollout, this is the safest order:

1. Auth and business profile
2. Image upload strategy
3. Menu CRUD
4. Order CRUD with `OPEN` and `COMPLETED` lifecycle
5. Pagination and filtering
6. Hardening, rate limits, auditing, and optional reporting

## Final Summary
The backend for this project is not just CRUD. It is a tenant-aware restaurant workflow system with three connected domains:

1. business identity
2. menu catalog
3. order lifecycle

If implemented well, the backend should expose roughly `13-16` practical endpoints, enforce all business validations server-side, support paginated list APIs, and most importantly preserve the order state machine:

- `OPEN` orders are editable
- `COMPLETED` orders are final

That rule should drive both database design and API behavior.
