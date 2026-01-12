# STEP 5: EC Backend - クリーンアーキテクチャ

## 概要

クリーンアーキテクチャで設計したECサイトのバックエンドAPIを作成します。
Domain Driven Design（DDD）の概念を取り入れ、ビジネスロジックを外部フレームワークから独立させます。

```bash
# 使用例
curl http://localhost:8080/api/v1/products
curl -X POST http://localhost:8080/api/v1/carts/{cartId}/items \
  -d '{"productId":"prod-1","quantity":2}'
curl -X POST http://localhost:8080/api/v1/orders -d '{"cartId":"cart-1"}'
```

## 学習目標

- [ ] クリーンアーキテクチャの4層構造
- [ ] エンティティと値オブジェクト
- [ ] ドメインサービス
- [ ] ユースケース（アプリケーション層）
- [ ] 依存性逆転の原則
- [ ] 手動DI（依存性注入）
- [ ] Docker マルチステージビルド
- [ ] GitHub Actions CI/CD

## 前提知識

- STEP 1〜4 で学んだ内容
- オブジェクト指向設計の基本

## 最終的なディレクトリ構成

```
step5-ec-backend/
├── go.mod
├── Makefile
├── docker-compose.yaml
├── docker/
│   └── Dockerfile
├── .github/
│   └── workflows/
│       ├── ci.yaml
│       └── cd.yaml
├── cmd/
│   └── api/
│       └── main.go              # エントリーポイント（手動DI）
└── internal/
    ├── domain/                  # ドメイン層（最重要）
    │   ├── entity/
    │   │   ├── product.go
    │   │   ├── product_test.go
    │   │   ├── cart.go
    │   │   └── order.go
    │   ├── valueobject/
    │   │   ├── money.go
    │   │   ├── money_test.go
    │   │   └── quantity.go
    │   ├── repository/          # インターフェース定義のみ
    │   │   ├── product.go
    │   │   ├── cart.go
    │   │   └── order.go
    │   └── service/
    │       └── pricing.go       # ドメインサービス
    ├── usecase/                 # ユースケース層
    │   ├── product/
    │   │   └── usecase.go
    │   ├── cart/
    │   │   └── usecase.go
    │   └── order/
    │       └── usecase.go
    ├── interface/               # インターフェース層
    │   ├── handler/
    │   │   ├── product.go
    │   │   ├── cart.go
    │   │   └── order.go
    │   ├── presenter/
    │   │   ├── product.go
    │   │   ├── cart.go
    │   │   └── order.go
    │   └── repository/          # 実装
    │       └── memory.go
    └── infrastructure/          # インフラ層
        ├── config/
        │   └── config.go
        └── logger/
            └── logger.go
```

---

## クリーンアーキテクチャの原則

### レイヤー構造と依存方向

```
┌──────────────────────────────────────────────────────┐
│                 Interface Layer                       │
│  (Handler, Presenter, Repository Implementation)      │
└───────────────────────┬──────────────────────────────┘
                        │ depends on
                        ▼
┌──────────────────────────────────────────────────────┐
│                  UseCase Layer                        │
│              (Application Logic)                      │
└───────────────────────┬──────────────────────────────┘
                        │ depends on
                        ▼
┌──────────────────────────────────────────────────────┐
│                  Domain Layer                         │
│  (Entity, ValueObject, Repository Interface, Service) │
└──────────────────────────────────────────────────────┘

重要: 内側のレイヤーは外側を一切知らない
```

### 依存性逆転

```
従来:
  UseCase → ConcreteRepository（具体的な実装に依存）

クリーンアーキテクチャ:
  UseCase → Repository Interface（抽象に依存）
               ↑
  ConcreteRepository（実装がインターフェースに依存）
```

---

## 実装手順

### Phase 1: プロジェクト初期化

- [ ] go modules を初期化
- [ ] ディレクトリ構造を作成
  ```bash
  mkdir -p cmd/api
  mkdir -p internal/domain/{entity,valueobject,repository,service}
  mkdir -p internal/usecase/{product,cart,order}
  mkdir -p internal/interface/{handler,presenter,repository}
  mkdir -p internal/infrastructure/{config,logger}
  mkdir -p docker .github/workflows
  ```

---

### Phase 2: 値オブジェクト（internal/domain/valueobject/）

**値オブジェクトの特徴:**
- 不変（Immutable）
- 値で比較される（IDを持たない）
- 自己完結したバリデーション

#### 2.1 Quantity（quantity.go）

- [ ] `Quantity` 構造体を定義
  - `value int` - 非公開フィールド

- [ ] `ErrInvalidQuantity` エラーを定義

- [ ] `NewQuantity(value int) (Quantity, error)` を実装
  - 0未満はエラー

- [ ] `MustNewQuantity(value int) Quantity` を実装
  - エラー時は panic（テスト用）

- [ ] `Value() int` getter を実装

- [ ] `Add(other Quantity) Quantity` を実装

- [ ] `Subtract(other Quantity) (Quantity, error)` を実装
  - 結果が負になる場合はエラー

- [ ] `IsZero() bool` を実装

- [ ] `GreaterThan(other Quantity) bool` を実装

- [ ] `Equals(other Quantity) bool` を実装

#### 2.2 Money（money.go）

- [ ] `Currency` 型を定義
  ```go
  type Currency string
  const (
      JPY Currency = "JPY"
      USD Currency = "USD"
  )
  ```

- [ ] エラーを定義
  - `ErrNegativeAmount`
  - `ErrInvalidCurrency`
  - `ErrCurrencyMismatch`

- [ ] `Money` 構造体を定義
  - `amount int64` - 金額（最小通貨単位）
  - `currency Currency`

- [ ] `NewMoney(amount int64, currency Currency) (Money, error)` を実装
  - 負の金額はエラー
  - 無効な通貨はエラー

- [ ] `MustNewMoney(amount int64, currency Currency) Money` を実装

- [ ] getter を実装
  - `Amount() int64`
  - `Currency() Currency`

- [ ] `Add(other Money) (Money, error)` を実装
  - 通貨が異なればエラー

- [ ] `Subtract(other Money) (Money, error)` を実装
  - 通貨が異なればエラー
  - 結果が負になればエラー

- [ ] `Multiply(multiplier int) (Money, error)` を実装
  - 負の乗数はエラー

- [ ] `Equals(other Money) bool` を実装
  - 金額と通貨が両方一致

- [ ] `IsZero() bool` を実装

---

### Phase 3: エンティティ（internal/domain/entity/）

**エンティティの特徴:**
- 一意のIDを持つ
- ライフサイクルがある
- ビジネスルールをカプセル化

#### 3.1 Product（product.go）

- [ ] `ProductID` 型を定義（`string` のエイリアス）

- [ ] `ProductStatus` 型を定義
  ```go
  type ProductStatus string
  const (
      ProductStatusActive       ProductStatus = "active"
      ProductStatusInactive     ProductStatus = "inactive"
      ProductStatusDiscontinued ProductStatus = "discontinued"
  )
  ```

- [ ] エラーを定義
  - `ErrInvalidProductID`
  - `ErrEmptyProductName`
  - `ErrInsufficientStock`

- [ ] `Product` 構造体を定義（フィールドは非公開）
  - `id ProductID`
  - `name string`
  - `description string`
  - `price valueobject.Money`
  - `stock valueobject.Quantity`
  - `status ProductStatus`
  - `createdAt time.Time`
  - `updatedAt time.Time`

- [ ] `NewProduct(id ProductID, name, description string, price Money, stock Quantity) (*Product, error)` を実装
  - IDが空ならエラー
  - 名前が空ならエラー
  - statusを`ProductStatusActive`で初期化

- [ ] getter を実装
  - `ID() ProductID`
  - `Name() string`
  - `Price() Money`
  - `Stock() Quantity`
  - `Status() ProductStatus`

- [ ] `CanPurchase(quantity Quantity) bool` を実装
  - ステータスがアクティブ かつ 在庫が十分

- [ ] `ReduceStock(quantity Quantity) error` を実装
  - 在庫不足ならエラー
  - `stock = stock.Subtract(quantity)`

- [ ] `AddStock(quantity Quantity)` を実装

- [ ] `IsAvailable() bool` を実装
  - アクティブで在庫あり

- [ ] `Deactivate()` を実装
  - ステータスを `ProductStatusInactive` に

#### 3.2 Cart（cart.go）

- [ ] `CartID` 型を定義

- [ ] `CartItem` 構造体を定義
  - `ProductID ProductID`
  - `Quantity valueobject.Quantity`
  - `UnitPrice valueobject.Money`

- [ ] エラーを定義
  - `ErrEmptyCart`
  - `ErrItemNotFound`

- [ ] `Cart` 構造体を定義
  - `id CartID`
  - `items map[ProductID]*CartItem`
  - `createdAt time.Time`
  - `updatedAt time.Time`

- [ ] `NewCart(id CartID) *Cart` を実装

- [ ] `AddItem(productID ProductID, quantity Quantity, unitPrice Money) error` を実装
  - 既存アイテムがあれば数量を加算
  - なければ新規追加

- [ ] `UpdateItemQuantity(productID ProductID, quantity Quantity) error` を実装
  - 数量が0なら削除

- [ ] `RemoveItem(productID ProductID) error` を実装

- [ ] `Items() []*CartItem` を実装

- [ ] `TotalAmount() Money` を実装
  - 各アイテムの `unitPrice * quantity` を合計

- [ ] `IsEmpty() bool` を実装

- [ ] `Clear()` を実装

#### 3.3 Order（order.go）

- [ ] `OrderID` 型を定義

- [ ] `OrderStatus` 型を定義
  ```go
  const (
      OrderStatusPending    OrderStatus = "pending"
      OrderStatusConfirmed  OrderStatus = "confirmed"
      OrderStatusShipped    OrderStatus = "shipped"
      OrderStatusDelivered  OrderStatus = "delivered"
      OrderStatusCancelled  OrderStatus = "cancelled"
  )
  ```

- [ ] `OrderItem` 構造体を定義

- [ ] エラーを定義
  - `ErrInvalidOrderTransition`

- [ ] `Order` 構造体を定義
  - `id OrderID`
  - `userID string`
  - `items []*OrderItem`
  - `subtotal Money`
  - `tax Money`
  - `total Money`
  - `status OrderStatus`

- [ ] `NewOrder(id OrderID, userID string, items []*OrderItem, subtotal, tax, total Money) *Order` を実装

- [ ] ステータス遷移メソッドを実装
  - `Confirm() error` - pending → confirmed
  - `Ship() error` - confirmed → shipped
  - `Deliver() error` - shipped → delivered
  - `Cancel() error` - pending/confirmed → cancelled

---

### Phase 4: ドメインサービス（internal/domain/service/）

**ドメインサービスの用途:**
- 複数のエンティティにまたがるロジック
- エンティティに属さないドメインロジック

#### PricingService（pricing.go）

- [ ] `PricingService` 構造体を定義
  - `taxRate float64` - 消費税率

- [ ] `NewPricingService(taxRate float64) *PricingService` を実装

- [ ] `PriceBreakdown` 構造体を定義
  - `Subtotal Money`
  - `Tax Money`
  - `Total Money`

- [ ] `CalculateCartPrice(cart *entity.Cart) (*PriceBreakdown, error)` を実装
  - 小計を計算
  - 税額を計算（小計 × 税率）
  - 合計を計算

---

### Phase 5: Repository インターフェース（internal/domain/repository/）

**重要**: ここではインターフェースの **定義のみ** を行う

#### ProductRepository（product.go）

- [ ] `ProductRepository` インターフェースを定義
  ```go
  type ProductRepository interface {
      FindByID(ctx context.Context, id entity.ProductID) (*entity.Product, error)
      FindAll(ctx context.Context) ([]*entity.Product, error)
      Save(ctx context.Context, product *entity.Product) error
      Update(ctx context.Context, product *entity.Product) error
  }
  ```

#### CartRepository（cart.go）

- [ ] `CartRepository` インターフェースを定義
  ```go
  type CartRepository interface {
      FindByID(ctx context.Context, id entity.CartID) (*entity.Cart, error)
      Save(ctx context.Context, cart *entity.Cart) error
      Update(ctx context.Context, cart *entity.Cart) error
      Delete(ctx context.Context, id entity.CartID) error
  }
  ```

#### OrderRepository（order.go）

- [ ] `OrderRepository` インターフェースを定義

---

### Phase 6: ユースケース（internal/usecase/）

**ユースケースの役割:**
- アプリケーション固有のビジネスルール
- エンティティやドメインサービスを組み合わせる
- トランザクション境界

#### 6.1 ProductUseCase（usecase/product/usecase.go）

- [ ] `UseCase` 構造体を定義
  - `productRepo repository.ProductRepository`

- [ ] `NewUseCase(productRepo repository.ProductRepository) *UseCase` を実装

- [ ] `GetAll(ctx context.Context) ([]*entity.Product, error)` を実装

- [ ] `GetByID(ctx context.Context, id entity.ProductID) (*entity.Product, error)` を実装

#### 6.2 CartUseCase（usecase/cart/usecase.go）

- [ ] `UseCase` 構造体を定義
  - `cartRepo repository.CartRepository`
  - `productRepo repository.ProductRepository`
  - `pricingService *domainservice.PricingService`

- [ ] `CreateCart(ctx context.Context) (*entity.Cart, error)` を実装

- [ ] `GetCart(ctx context.Context, cartID entity.CartID) (*entity.Cart, error)` を実装

- [ ] `AddToCartInput` 構造体を定義

- [ ] `AddToCart(ctx context.Context, input AddToCartInput) (*entity.Cart, error)` を実装
  - カートを取得
  - 商品を取得
  - 商品が購入可能かチェック（`CanPurchase`）
  - カートにアイテムを追加
  - カートを更新

- [ ] `GetCartWithPrice(ctx context.Context, cartID) (*CartWithPrice, error)` を実装
  - カートと価格内訳を返す

#### 6.3 OrderUseCase（usecase/order/usecase.go）

- [ ] `CreateOrderInput` 構造体を定義

- [ ] `CreateOrder(ctx context.Context, input CreateOrderInput) (*entity.Order, error)` を実装
  - カートを取得
  - 空のカートはエラー
  - 各商品の在庫を確認
  - 価格を計算
  - 注文を作成
  - 各商品の在庫を減らす
  - カートをクリア
  - 注文を保存

---

### Phase 7: Presenter（internal/interface/presenter/）

**Presenterの役割:**
- エンティティをDTOに変換
- HTTPレスポンス用のフォーマット

#### ProductPresenter（presenter/product.go）

- [ ] `ProductResponse` 構造体を定義
  - `ID string`
  - `Name string`
  - `Price int64`
  - `Currency string`
  - `Stock int`
  - `Status string`

- [ ] `ProductPresenter` 構造体を定義

- [ ] `ToResponse(product *entity.Product) *ProductResponse` を実装

- [ ] `ToListResponse(products []*entity.Product) []*ProductResponse` を実装

#### 同様に CartPresenter, OrderPresenter を実装

---

### Phase 8: Handler（internal/interface/handler/）

- [ ] `ProductHandler` を実装
  - UseCase と Presenter を使用

- [ ] `CartHandler` を実装

- [ ] `OrderHandler` を実装

---

### Phase 9: Repository実装（internal/interface/repository/）

#### InMemory実装（memory.go）

- [ ] `InMemoryProductRepository` を実装
- [ ] `InMemoryCartRepository` を実装
- [ ] `InMemoryOrderRepository` を実装

---

### Phase 10: main.go（手動DI）

**重要**: Wire等のDIコンテナを使わず、明示的に依存関係を注入

- [ ] 設定を読み込み

- [ ] Repository を初期化
  ```go
  productRepo := repository.NewInMemoryProductRepository()
  cartRepo := repository.NewInMemoryCartRepository()
  orderRepo := repository.NewInMemoryOrderRepository()
  ```

- [ ] ドメインサービスを初期化
  ```go
  pricingService := domainservice.NewPricingService(cfg.Tax.Rate)
  ```

- [ ] ユースケースを初期化
  ```go
  productUseCase := product.NewUseCase(productRepo)
  cartUseCase := cart.NewUseCase(cartRepo, productRepo, pricingService)
  orderUseCase := order.NewUseCase(orderRepo, cartRepo, productRepo, pricingService)
  ```

- [ ] Presenter を初期化
  ```go
  productPresenter := presenter.NewProductPresenter()
  ```

- [ ] Handler を初期化
  ```go
  productHandler := handler.NewProductHandler(productUseCase, productPresenter)
  ```

- [ ] ルートを登録してサーバー起動

---

### Phase 11: Docker（docker/Dockerfile）

- [ ] マルチステージビルドで Dockerfile を作成
  ```dockerfile
  # Build stage
  FROM golang:1.22-alpine AS builder
  WORKDIR /app
  COPY go.mod go.sum ./
  RUN go mod download
  COPY . .
  RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o server ./cmd/api

  # Run stage
  FROM alpine:3.19
  RUN apk --no-cache add ca-certificates
  WORKDIR /app
  COPY --from=builder /app/server .
  EXPOSE 8080
  CMD ["./server"]
  ```

---

### Phase 12: CI/CD（.github/workflows/）

#### ci.yaml

- [ ] トリガー設定（push/PR to main）
- [ ] Lint ジョブ（golangci-lint）
- [ ] Test ジョブ（go test -race）
- [ ] Build ジョブ
- [ ] Docker Build ジョブ

#### cd.yaml

- [ ] トリガー設定（タグ push）
- [ ] Docker イメージビルド & プッシュ

---

### Phase 13: テスト

- [ ] `TestNewMoney` - 値オブジェクトのテスト
- [ ] `TestMoney_Add` - 同一通貨の加算
- [ ] `TestMoney_Add_CurrencyMismatch` - 通貨不一致エラー
- [ ] `TestNewProduct` - エンティティのテスト
- [ ] `TestProduct_CanPurchase` - ビジネスルールのテスト
- [ ] `TestProduct_ReduceStock` - 在庫操作のテスト

---

### Phase 14: 動作確認

- [ ] サーバー起動
  ```bash
  go run ./cmd/api
  ```

- [ ] 商品一覧
  ```bash
  curl http://localhost:8080/api/v1/products
  ```

- [ ] カート作成
  ```bash
  curl -X POST http://localhost:8080/api/v1/carts
  ```

- [ ] カートに商品追加
  ```bash
  curl -X POST http://localhost:8080/api/v1/carts/{cartId}/items \
    -d '{"productId":"prod-1","quantity":2}'
  ```

- [ ] 注文作成
  ```bash
  curl -X POST http://localhost:8080/api/v1/orders \
    -d '{"cartId":"cart-xxx"}'
  ```

---

## クリーンアーキテクチャのメリット

1. **テスタビリティ**: 各層を独立してテスト可能
2. **保守性**: ビジネスルールが明確に分離
3. **柔軟性**: 実装の交換が容易（DB変更など）
4. **独立性**: フレームワークに依存しない

---

## 検証方法

```bash
# テスト実行
go test -v ./...

# カバレッジ
go test -cover ./internal/domain/...

# ビルド
go build ./cmd/api

# Docker ビルド
docker build -f docker/Dockerfile -t ec-backend .
```

---

## 参照

完成形のコードは [solutions/step5-ec-backend/](../solutions/step5-ec-backend/) を参照してください。

---

## カリキュラム完了

おめでとうございます！
これで Go言語実践学習カリキュラムは完了です。

### 習得したスキル

- Go の基本からプロダクションレベルまでの設計パターン
- REST API の設計と実装
- データベース連携
- 認証・認可
- 並行処理
- クリーンアーキテクチャ
- CI/CD パイプライン

### 次のステップの提案

- gRPC の学習
- GraphQL の実装
- Kubernetes へのデプロイ
- マイクロサービスアーキテクチャ
- パフォーマンスチューニング
