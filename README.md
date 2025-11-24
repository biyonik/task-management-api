# 🎯 Task Management API - Temiz Mimari ile Go

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Architecture](https://img.shields.io/badge/Architecture-Clean-blue.svg)]()

**Trello/Asana** benzeri task management sistemi. **Conduit-Go** framework ile geliştirilmiş, **temiz mimari** prensiplerine uygun, profesyonel bir API.

---

## 📋 İçindekiler

- [Temiz Mimari](#-temiz-mimari-clean-architecture)
- [Özellikler](#-özellikler)
- [Kurulum](#-kurulum)
- [Kullanım](#-kullanım)
- [API Endpoints](#-api-endpoints)
- [Veritabanı](#-veritabanı-şeması)
- [Mimari Detayları](#-mimari-detayları)

---

## 🏗️ Temiz Mimari (Clean Architecture)

Bu proje **katmanlı mimari** kullanır. Her katman sadece kendi sorumluluğuna odaklanır:

```
┌─────────────────────────────────────────────────────────────┐
│                   HTTP LAYER (Controllers)                   │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  📥 HTTP Request/Response Handling                  │   │
│  │  ✅ Sadece parse, call service, return response     │   │
│  │  ❌ Business logic YOK!                             │   │
│  └─────────────────────────────────────────────────────┘   │
└────────────────────────┬────────────────────────────────────┘
                         │
┌────────────────────────▼────────────────────────────────────┐
│                   SERVICE LAYER (Business Logic)             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  🧠 Tüm business logic BURADA                       │   │
│  │  ✅ Validation                                      │   │
│  │  ✅ Authorization (yetki kontrolü)                  │   │
│  │  ✅ Business rules                                  │   │
│  │  ✅ Event dispatching                               │   │
│  │  ❌ HTTP bilgisi YOK! (framework-agnostic)         │   │
│  └─────────────────────────────────────────────────────┘   │
└────────────────────────┬────────────────────────────────────┘
                         │
┌────────────────────────▼────────────────────────────────────┐
│                   REPOSITORY LAYER (Data Access)             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  💾 Sadece database işlemleri                       │   │
│  │  ✅ CRUD operations                                 │   │
│  │  ✅ Query building                                  │   │
│  │  ❌ Business logic YOK!                             │   │
│  └─────────────────────────────────────────────────────┘   │
└────────────────────────┬────────────────────────────────────┘
                         │
                    ┌────▼────┐
                    │  MySQL  │
                    └─────────┘
```

### 🎯 Neden Bu Mimari?

**❌ Kötü Mimari (Fat Controllers):**
```go
// Controller'da tüm logic var (KÖTÜ!)
func (ctrl *Controller) Create(w http.ResponseWriter, r *http.Request) {
    // Parse request...
    // Validation...
    // Authorization...
    // Database insert...
    // Business rules...
    // Event dispatch...
    // Response...
    // 200 satır kod!
}
```

**✅ Temiz Mimari (Thin Controllers):**
```go
// Controller sadece HTTP handling yapar (İYİ!)
func (ctrl *WorkspaceController) Create(w http.ResponseWriter, r *http.Request) {
    // 1. Parse request
    var req CreateWorkspaceRequest
    json.NewDecoder(r.Body).Decode(&req)

    // 2. Call service (tüm logic burada)
    workspace, err := ctrl.service.Create(req.Name, req.Description, userID)

    // 3. Return response
    response.JSON(w, http.StatusCreated, workspace)
    // Sadece 10 satır!
}
```

**Avantajları:**
- ✅ **Test edilebilir** - Service'ler HTTP'den bağımsız
- ✅ **Bakım kolay** - Her katman kendi işini yapar
- ✅ **Yeniden kullanılabilir** - Service'ler farklı yerlerden çağrılabilir
- ✅ **SOLID prensiplerine uygun**

---

## ✨ Özellikler

### 🎯 Temel Özellikler

- ✅ **Workspace Yönetimi** - Çalışma alanları oluştur, üye ekle
- ✅ **Board Sistemi** - Panolar (Kanban boards)
- ✅ **List & Card** - ToDo, In Progress, Done listeleri
- ✅ **Drag & Drop** - Kart taşıma (API desteği)
- ✅ **Assignment** - Görevleri kullanıcılara atama
- ✅ **Labels** - Renkli etiketler
- ✅ **Comments** - Kart yorumları
- ✅ **Attachments** - Dosya ekleri
- ✅ **Checklist** - Alt görevler
- ✅ **Activity Log** - Kim ne yaptı takibi

### 🔐 Güvenlik

- ✅ **JWT Authentication**
- ✅ **Role-Based Authorization** (Owner, Admin, Member, Viewer)
- ✅ **CSRF Protection**
- ✅ **Rate Limiting**
- ✅ **SQL Injection Protection**

### 🚀 Performans

- ✅ **Redis Caching**
- ✅ **Optimized Queries**
- ✅ **Connection Pooling**

---

## 🚀 Kurulum

### Ön Gereksinimler

- **Go** 1.22+
- **Docker** & Docker Compose
- **Make**

### 1. Projeyi Clone Edin

```bash
git clone https://github.com/biyonik/task-management-api.git
cd task-management-api
```

### 2. Environment Dosyası

```bash
cp .env.example .env
# .env dosyasını düzenleyin
```

### 3. Docker'ı Başlatın

```bash
make docker-up
```

Bu komut şunları başlatır:
- **MySQL 8.0** (Port: 3306)
- **Redis** (Port: 6379)
- **Mailhog** (Port: 8025)

### 4. Uygulamayı Çalıştırın

```bash
make run
```

API: **http://localhost:8000**

---

## 📖 Kullanım

### Hızlı Başlangıç

#### 1. Workspace Oluştur

```bash
curl -X POST http://localhost:8000/api/workspaces \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Proje Adı",
    "description": "Proje açıklaması"
  }'
```

#### 2. Board Oluştur

```bash
curl -X POST http://localhost:8000/api/boards \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "workspace_id": 1,
    "name": "Sprint 1",
    "color": "#0079BF"
  }'
```

#### 3. Card Oluştur

```bash
curl -X POST http://localhost:8000/api/cards \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "list_id": 1,
    "title": "API geliştir",
    "description": "User authentication API",
    "priority": "high",
    "due_date": "2025-12-01T10:00:00Z"
  }'
```

---

## 🔌 API Endpoints

### Workspace Endpoints

| Method | Endpoint | Açıklama | Auth |
|--------|----------|----------|------|
| `GET` | `/api/workspaces` | Tüm workspace'leri listele | ✅ |
| `POST` | `/api/workspaces` | Yeni workspace oluştur | ✅ |
| `GET` | `/api/workspaces/show?id=1` | Workspace detayı | ✅ |
| `PUT` | `/api/workspaces/update?id=1` | Workspace güncelle | ✅ |
| `DELETE` | `/api/workspaces/delete?id=1` | Workspace sil | ✅ Owner |
| `GET` | `/api/workspaces/members?id=1` | Üyeleri listele | ✅ |
| `POST` | `/api/workspaces/members` | Üye ekle | ✅ Admin |

### Board Endpoints

| Method | Endpoint | Açıklama |
|--------|----------|----------|
| `GET` | `/api/boards?workspace_id=1` | Board'ları listele |
| `POST` | `/api/boards` | Yeni board oluştur |
| `GET` | `/api/boards/{id}` | Board detayı |
| `PUT` | `/api/boards/{id}` | Board güncelle |
| `DELETE` | `/api/boards/{id}` | Board sil |

### Card Endpoints

| Method | Endpoint | Açıklama |
|--------|----------|----------|
| `GET` | `/api/cards?list_id=1` | Kartları listele |
| `POST` | `/api/cards` | Yeni kart oluştur |
| `GET` | `/api/cards/{id}` | Kart detayı |
| `PUT` | `/api/cards/{id}` | Kart güncelle |
| `POST` | `/api/cards/{id}/move` | Kartı taşı |
| `POST` | `/api/cards/{id}/complete` | Kartı tamamla |
| `POST` | `/api/cards/{id}/assign` | Kullanıcı ata |
| `POST` | `/api/cards/{id}/labels` | Label ekle |
| `GET` | `/api/cards/assigned` | Bana atanan kartlar |

---

## 🗄️ Veritabanı Şeması

### Domain Model İlişkileri

```
┌──────────────┐        ┌──────────────┐        ┌──────────────┐
│  Workspace   │◄───────│    Board     │◄───────│     List     │
│              │  1:N   │              │  1:N   │              │
│  - name      │        │  - name      │        │  - name      │
│  - owner_id  │        │  - color     │        │  - position  │
└──────┬───────┘        └──────────────┘        └───────┬──────┘
       │                                                 │
       │ N:M                                            │ 1:N
       │ (members)                                      │
       │                                         ┌──────▼──────┐
┌──────▼───────┐                                │     Card    │
│     User     │◄───────────────────────────────┤             │
│              │  N:M (assignments)             │  - title    │
│  - name      │                                │  - priority │
│  - email     │                                │  - due_date │
└──────────────┘                                └───────┬─────┘
                                                        │
                                                        │ 1:N
                                              ┌─────────┴────────┐
                                              │                  │
                                       ┌──────▼──────┐   ┌──────▼──────┐
                                       │   Comment   │   │ Attachment  │
                                       │             │   │             │
                                       │  - content  │   │  - file_url │
                                       └─────────────┘   └─────────────┘

┌──────────────┐        ┌──────────────┐
│    Label     │────────│  CardLabel   │ (pivot table)
│              │  N:M   │              │
│  - name      │        └──────────────┘
│  - color     │
└──────────────┘
```

### Ana Tablolar

#### `workspaces`
```sql
id, name, description, owner_id, is_active,
created_at, updated_at, deleted_at
```

#### `boards`
```sql
id, workspace_id, name, description, color,
is_favorite, position, created_at, updated_at, deleted_at
```

#### `lists`
```sql
id, board_id, name, position,
created_at, updated_at, deleted_at
```

#### `cards`
```sql
id, list_id, title, description, position,
due_date, priority, is_completed, completed_at,
created_at, updated_at, deleted_at
```

#### `activities`
```sql
id, workspace_id, board_id, card_id, user_id,
action, entity_type, entity_id, old_value, new_value,
created_at
```

---

## 🏛️ Mimari Detayları

### Dizin Yapısı

```
task-management-api/
├── cmd/api/                    # Application entry point
│   └── main.go
├── internal/
│   ├── models/                 # Domain models
│   │   ├── workspace.go
│   │   ├── board.go
│   │   ├── card.go
│   │   ├── label.go
│   │   ├── comment.go
│   │   └── activity.go
│   ├── repositories/          # Data access layer
│   │   ├── workspace_repository.go
│   │   ├── board_repository.go
│   │   └── card_repository.go
│   ├── services/              # Business logic layer ⭐
│   │   ├── workspace_service.go
│   │   ├── board_service.go
│   │   └── card_service.go
│   ├── controllers/           # HTTP handlers (thin)
│   │   ├── workspace_controller.go
│   │   ├── board_controller.go
│   │   └── card_controller.go
│   ├── middleware/
│   ├── router/
│   └── http/
├── pkg/                       # Conduit-Go framework
├── migrations/
├── docker-compose.yml
├── Makefile
└── README.md
```

### Service Layer Örneği

**WorkspaceService** - Tüm business logic burada:

```go
type WorkspaceService struct {
    workspaceRepo *repositories.WorkspaceRepository
}

// Create - Workspace oluştur (validation + business rules)
func (s *WorkspaceService) Create(name, description string, ownerID int64) (*models.Workspace, error) {
    // 1. Validation
    if name == "" {
        return nil, errors.New("workspace adı boş olamaz")
    }

    // 2. Workspace oluştur
    workspace := &models.Workspace{
        Name:        name,
        Description: description,
        OwnerID:     ownerID,
        IsActive:    true,
    }

    workspaceID, err := s.workspaceRepo.Create(workspace)
    if err != nil {
        return nil, err
    }

    // 3. Owner'ı otomatik üye olarak ekle (business rule)
    s.workspaceRepo.AddMember(workspaceID, ownerID, models.MemberRoleOwner)

    // 4. Event dispatch (activity log)
    // TODO: Dispatch WorkspaceCreated event

    return workspace, nil
}

// CanManage - Yetki kontrolü (authorization logic)
func (s *WorkspaceService) CanManage(workspaceID, userID int64) (bool, error) {
    workspace, _ := s.workspaceRepo.FindByID(workspaceID)

    // Owner her zaman yönetebilir
    if workspace.IsOwner(userID) {
        return true, nil
    }

    // Admin de yönetebilir
    role, _ := s.workspaceRepo.GetMemberRole(workspaceID, userID)
    return *role == models.MemberRoleAdmin, nil
}
```

### Controller Örneği (Ultra Thin!)

```go
func (ctrl *WorkspaceController) Create(w http.ResponseWriter, r *http.Request) {
    // 1. Parse
    var req CreateWorkspaceRequest
    json.NewDecoder(r.Body).Decode(&req)

    // 2. Call service (TÜM LOGIC BURADA!)
    workspace, err := ctrl.service.Create(req.Name, req.Description, userID)

    // 3. Response
    response.JSON(w, http.StatusCreated, workspace)
}
```

**Farkı görüyor musunuz?**
- ❌ **Validation** controller'da değil → Service'te!
- ❌ **Business rules** controller'da değil → Service'te!
- ❌ **Authorization** controller'da değil → Service'te!
- ✅ **Controller** sadece HTTP handling yapar

---

## 🎯 Dependency Injection

Container kullanarak **loose coupling**:

```go
// Repository register
c.Register(func(c *container.Container) (*repositories.WorkspaceRepository, error) {
    db := c.MustGet(reflect.TypeOf((*sql.DB)(nil))).(*sql.DB)
    grammar := c.MustGet(...).(database.Grammar)
    return repositories.NewWorkspaceRepository(db, grammar), nil
})

// Service register (repository'yi inject eder)
c.Register(func(c *container.Container) (*services.WorkspaceService, error) {
    repo := c.MustGet(reflect.TypeOf((*repositories.WorkspaceRepository)(nil)))
    return services.NewWorkspaceService(repo), nil
})

// Controller register (service'i inject eder)
c.Register(func(c *container.Container) (*controllers.WorkspaceController, error) {
    service := c.MustGet(reflect.TypeOf((*services.WorkspaceService)(nil)))
    return controllers.NewWorkspaceController(service), nil
})
```

---

## 🧪 Test Edilebilirlik

Service layer HTTP'den bağımsız olduğu için çok kolay test edilir:

```go
func TestWorkspaceService_Create(t *testing.T) {
    // Mock repository
    mockRepo := &MockWorkspaceRepository{}

    // Service oluştur
    service := services.NewWorkspaceService(mockRepo)

    // Test
    workspace, err := service.Create("Test Workspace", "Description", 1)

    // Assertions
    assert.NoError(t, err)
    assert.Equal(t, "Test Workspace", workspace.Name)
    assert.True(t, workspace.IsActive)
}
```

**HTTP server'a ihtiyaç yok!** 🎉

---

## 🛠️ Geliştirme

```bash
make help           # Tüm komutları göster
make run            # Uygulamayı çalıştır
make test           # Testleri çalıştır
make docker-up      # Docker başlat
make docker-down    # Docker durdur
make fmt            # Kodu formatla
```

---

## 📝 License

MIT License - Detaylar için [LICENSE](LICENSE) dosyasına bakın.

---

## 👨‍💻 Yazar

**Ahmet Altun**
- Email: ahmet.altun60@gmail.com
- GitHub: [@biyonik](https://github.com/biyonik)
- LinkedIn: [linkedin.com/in/biyonik](https://linkedin.com/in/biyonik)

---

## 🙏 Teşekkürler

Bu proje **Conduit-Go** framework kullanılarak geliştirilmiştir.

**⭐ Temiz mimariyi beğendiyseniz yıldız vermeyi unutmayın!**
