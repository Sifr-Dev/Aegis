<div align="center">

<img src="assets/banner.svg" alt="Aegis — واجهة برمجية متعددة الطبقات للمصادقة وعميل React" width="100%">

# Aegis

**واجهة Go متعددة الطبقات للمصادقة والمهام، مع عميل React ودوران حقيقي لجلسات التحديث.**

<p>
  <img alt="Go 1.26.3" src="https://img.shields.io/badge/GO-1.26.3-00ADD8?style=for-the-badge&logo=go&logoColor=white&labelColor=05070a">
  <img alt="React 18" src="https://img.shields.io/badge/REACT-18-61DAFB?style=for-the-badge&logo=react&logoColor=white&labelColor=05070a">
  <img alt="Tests: 65 Go + 11 frontend" src="https://img.shields.io/badge/TESTS-65_GO_%2B_11_FRONTEND-39c5cf?style=for-the-badge&labelColor=05070a">
  <img alt="License MIT" src="https://img.shields.io/badge/LICENSE-MIT-2ea043?style=for-the-badge&labelColor=05070a">
  <img alt="CI" src="https://github.com/Sifr-Dev/Aegis/actions/workflows/ci.yml/badge.svg">
</p>

<p dir="rtl" align="right">
  <a href="README.md">English</a> | <strong>العربية</strong>
</p>

</div>

<p dir="rtl" align="right">
  <img src="assets/negative-mark.svg" alt="Negative" width="28">
</p>

> Aegis سطح مصادقة متكامل: معالجات chi، وحالات استخدام، ومستودعات sqlc، وعائلات جلسات مدعومة بـ Redis، وواجهة Vite تُبقي رمز التحديث خارج JavaScript.

## ما هو Aegis

Aegis واجهة REST مكتوبة بـ Go مع عميل React/TypeScript للتسجيل وتسجيل الدخول وملكية المهام وإدارة صريحة للمسؤولين. الخلفية متعددة الطبقات — التسليم (chi)، حالات الاستخدام، واجهات النطاق، البنية التحتية (pgx/sqlc وRedis وJWT) — والواجهة تستهلك عقد OpenAPI موثّقًا. هذا تنفيذ حقيقي بسطح تشغيلي صغير عن قصد: الادعاءات أدناه تصف هذا المستودع لا نشرًا افتراضيًا.

مسار وحدة Go هو `github.com/Sifr-Dev/Aegis`، واسم الخدمة `aegis-api`، والمستودع `Sifr-Dev/Aegis`. وتُظهر واجهة المتصفح وعنوان الصفحة اسم Aegis.

## الإمكانات الحالية

### المصادقة والجلسات

- **التسجيل وتسجيل الدخول والتحديث والخروج** مع تطبيع البريد الإلكتروني (إزالة الفراغات وتحويله إلى أحرف صغيرة) وفهرس تفريد للبريد المطبَّع أُضيف في الترحيل `000004_normalize_user_identity` (`internal/usecase/`، `migrations/`).
- **رموز JWT مقيّدة بالغرض** — HS256 فقط، مع `token_use` و`sid` و`jti` والمُصدر والجمهور والموضوع و`iat` و`nbf` و`exp`؛ ورمز التحديث يُرفض في المسارات المحمية (`internal/infra/auth/`؛ `auth_test.go`).
- **عائلات رموز مدعومة بجلسات Redis** — يخزّن Redis معرّفات JTI الحالية للوصول والتحديث في كل عائلة، فلا يمكن استبدال JTI داخل العائلة (`internal/infra/auth/`، `internal/repository/`).
- **دوران محدود لرمز التحديث** — يستهلك الدوران JTI الحالي ذريًا، ويحافظ على الانتهاء المطلق للعائلة، ويُصدر دور قاعدة البيانات الحالي؛ وإعادة استخدام رمز مستهلك تُبطل العائلة اللاحقة، والخروج يُبطل العائلة (`internal/usecase/`؛ `usecase_test.go`).
- **حدود تخزين المتصفح** — رمز التحديث ملف تعريف ارتباط HttpOnly مقصور على المضيف، وSameSite، ولا يظهر في JSON ولا لـ JavaScript؛ ورمز الوصول يقيم في الذاكرة فقط ويُستعاد عبر ملف التحديث عند إعادة التحميل، وتتشارك الطلبات المتزامنة عملية تحديث واحدة بين التبويبات عبر Web Locks و`BroadcastChannel` (`frontend/src/api/session.ts`؛ 10 اختبارات Node).
- **سياسة أصل ملف الارتباط** — يتحقق التحديث والخروج من `Origin` مقابل قائمة CORS الدقيقة أو مضيف الطلب؛ ويشترط `SameSite=None` وجود `Secure` وOrigin صريح (`internal/delivery/handler/cookie_origin.go`؛ اختبارات المعالجات).
- **توفير صريح لحساب المسؤول** — لا يُنشئ بدء التشغيل حسابًا ولا يرقّيه أبدًا؛ و`cmd/admin` ينشئ حسابًا فقط عندما لا يكون البريد المطبَّع موجودًا (`cmd/admin/main.go`).
- **تفويض بالدور الحالي** — مسارات المسؤول تحلّ الدور من قاعدة البيانات في كل طلب بدل الثقة بادعاء داخل الرمز (`internal/delivery/handler/middleware/auth.go`).

### معالجة الطلبات

- **CORS صريح** من `CORS_ALLOWED_ORIGINS`: تُرفض أحرف البدل ومعلومات المستخدم والمسارات والاستعلامات والأجزاء؛ ويُشترط HTTPS في الإنتاج؛ ولا تُثبَّت الوسيطة عند قائمة سماح فارغة (`router.go`، `middleware_test.go`).
- **JSON محدود** — يُشترط `Content-Type: application/json`، وتُرفض الحقول غير المعروفة وJSON الزائد، ويُطبَّق `REQUEST_MAX_BODY_BYTES` (`handler_test.go`).
- **تحديد المعدل** — زيادة وانتهاء ذريان عبر سكربت Lua في Redis، ومدة صلاحية حقيقية في ترويسات الحد، ونطاق منفصل للمصادقة، وتخطٍّ لطلب الفحص المسبق، وفشل مغلق افتراضيًا (`internal/delivery/handler/middleware/ratelimit.go`).
- **حد الوكيل الموثوق** — تُتجاهل ترويسات التمرير ما لم يكن النظير داخل `TRUSTED_PROXY_CIDRS`؛ وتُقيَّم السلاسل من اليمين إلى اليسار؛ ولا يُستخدم `X-Real-IP` كبديل أبدًا (`middleware/clientip.go`؛ `middleware_test.go`).
- **عمليات CRUD للمهام ومسارات المسؤول** تحت `/api/v1`، موثّقة في `docs/openapi.yaml` (`task_handler.go`، `admin_handler.go`).
- **نقطة فحص صحة وإغلاق رشيق** في `cmd/api/main.go`.

### سطح التحقق

- **59 اختبار وحدة Go** إضافةً إلى **6 اختبارات تكامل بخدمات حقيقية** (65 إجمالًا، `go test ./...`).
- **10 اختبارات للواجهة** عبر مشغّل اختبارات Node (`npm test`).
- **اختبار Playwright واحد** من طرف إلى طرف: تسجيل الدخول ← لوحة محمية ← الخروج (`frontend/e2e/auth.spec.mjs`).
- **أربع وظائف CI** — تنسيق Go وvet وrace والبناء؛ تكامل PostgreSQL وRedis مع الترحيلات وكشف انحراف sqlc؛ بناء الحاوية واختبار تشغيل دخاني؛ اختبار الواجهة وبناؤها وتدقيق التبعيات واختبار المتصفح.

## البدء السريع

```sh
git clone https://github.com/Sifr-Dev/Aegis.git
cd Aegis
cp .env.example .env
```

اضبط `JWT_SECRET` على قيمة فريدة لا تقل عن 32 بايت (`openssl rand -hex 32`)؛ الملف النموذجي يتركه فارغًا عن قصد. ثم:

```sh
docker compose up -d --build api      # PostgreSQL وRedis والترحيلات والواجهة
```

تستمع الخدمة على `http://localhost:8080` وتقدّم الواجهة الأمامية المبنية. ولحلقة تطوير على المضيف:

```sh
docker compose up -d postgres redis
make migrate-up
make run          # خادم Vite التطويري على :3000 يمرّر /api إلى الواجهة الخلفية
```

أنشئ أول مسؤول صراحةً:

```sh
ADMIN_EMAIL=owner@example.com \
ADMIN_PASSWORD='use-a-unique-password-of-at-least-12-bytes' \
ADMIN_NAME='Owner' \
go run ./cmd/admin
```

سجّل مستخدمًا ثم استدعِ مسارًا محميًا:

```sh
curl -i -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"name":"John Doe","email":"john@example.com","password":"secret123"}'

curl -i -c cookies.txt -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"john@example.com","password":"secret123"}'
```

رمز الوصول في `data.access_token`، وجلسة التحديث هي ملف تعريف ارتباط HttpOnly. يستبدل `POST /api/v1/auth/refresh` ملف الارتباط دون تمديد الانتهاء المطلق للعائلة.

## الاستخدام

- `/login` و`/register` للدخول وإنشاء الحساب.
- `/` لوحة تعرض إحصاءات المهام وأحدثها.
- `/tasks` لإدارة المهام: العنوان والوصف والحالة (`pending` أو `in_progress` أو `completed`) وتاريخ الاستحقاق.
- `/profile` لبيانات الحساب الحالي.
- `/god-eye` لوحة المسؤول: قائمة المستخدمين ومهامهم وترقية مستخدم إلى مسؤول؛ تظهر في التنقل للمسؤول فقط، وتفرض الواجهة الخلفية الدور من قاعدة البيانات.

## البنية والتنفيذ

```text
┌─────────────────────────────────────────────────────┐
│ التسليم       معالجات chi، الوسائط، CORS، JSON       │
├─────────────────────────────────────────────────────┤
│ حالات الاستخدام  خدمات المستخدم والمهمة والمسؤول     │
├─────────────────────────────────────────────────────┤
│ النطاق        الكيانات وDTOs وواجهات المستودعات      │
├─────────────────────────────────────────────────────┤
│ البنية التحتية  pgx/sqlc، جلسات Redis، JWT           │
└─────────────────────────────────────────────────────┘
```

| المسار | المسؤولية |
|---|---|
| `cmd/api/` | جذر التركيب ودورة حياة الخادم |
| `cmd/admin/` | توفير صريح للمسؤول دون ترقية تلقائية |
| `config/` | تحليل متغيّرات البيئة والتحقق منها |
| `internal/delivery/handler/` | المعالجات والموجّه والوسائط والردود |
| `internal/usecase/` | خدمات التطبيق |
| `internal/domain/` | الكيانات وDTOs والأخطاء والواجهات |
| `internal/infra/auth/` | مدير JWT ومخازن الجلسات |
| `internal/repository/` | محوّلات مدعومة بـ sqlc |
| `migrations/`, `sqlc/queries/` | المخطط ومصدر الاستعلامات |
| `frontend/` | عميل React/TypeScript واختبار Playwright |
| `docs/openapi.yaml` | عقد HTTP |

## الإعداد

تُقرأ القيم من متغيّرات البيئة، ويمكن لملف `.env` المحلي أن يملأ القيم الناقصة في بيئة غير إنتاجية فقط. المتغيّرات المحقونة تتقدّم على الملف، وعمليات الإنتاج لا تقرأ `.env`.

| المتغيّر | الافتراضي | الغرض |
|---|---|---|
| `APP_NAME` | مطلوب | اسم التطبيق (`aegis-api`) |
| `APP_VERSION` | مطلوب | إصدار التطبيق |
| `APP_ENV` | مطلوب | `local` أو `dev` أو `prod` |
| `LOG_LEVEL` | مطلوب | `debug`, `info`, `warn`, `error` |
| `HTTP_PORT` | مطلوب | منفذ HTTP (`8080`) |
| `HTTP_READ_TIMEOUT` | مطلوب | مهلة القراءة |
| `HTTP_WRITE_TIMEOUT` | مطلوب | مهلة الكتابة |
| `HTTP_SHUTDOWN_TIMEOUT` | مطلوب | مهلة الإغلاق الرشيق |
| `DATABASE_URL` | مطلوب | اتصال PostgreSQL |
| `DB_MAX_CONNS` | `10` | أقصى اتصالات قاعدة البيانات |
| `DB_MIN_CONNS` | `2` | أدنى اتصالات قاعدة البيانات |
| `DB_MAX_CONN_IDLE_TIME` | `15m` | أقصى زمن خمول للاتصال |
| `DB_MAX_CONN_LIFETIME` | `1h` | أقصى عمر للاتصال |
| `REDIS_URL` | مطلوب | اتصال Redis |
| `JWT_SECRET` | مطلوب | سر HS256، 32 بايت على الأقل |
| `JWT_ISSUER` | `aegis-api` | مُصدر الرمز |
| `JWT_AUDIENCE` | `aegis-api-client` | جمهور الرمز |
| `JWT_ACCESS_EXPIRATION` | مطلوب | عمر رمز الوصول |
| `JWT_REFRESH_EXPIRATION` | مطلوب | الانتهاء المطلق لعائلة التحديث |
| `CORS_ALLOWED_ORIGINS` | فارغ | قائمة أصول مفصولة بفواصل؛ فارغة تعني same-origin فقط |
| `RATE_LIMIT_MAX_REQUESTS` | `100` | أقصى طلبات في النافذة |
| `RATE_LIMIT_WINDOW` | `1m` | نافذة الحد |
| `RATE_LIMIT_FAIL_OPEN` | `false` | سلوك عند تعذّر Redis |
| `RATE_LIMIT_SCOPE` | `api` | نطاق مفاتيح الحد |
| `TRUSTED_PROXY_CIDRS` | فارغ | وكلاء موثوقون لترويسات التمرير |
| `REQUEST_MAX_BODY_BYTES` | `1048576` | حد جسم الطلب |
| `AUTH_COOKIE_NAME` | `refresh_token` | اسم ملف ارتباط التحديث |
| `AUTH_COOKIE_PATH` | `/api/v1/auth` | مسار ملف الارتباط |
| `AUTH_COOKIE_SECURE` | `false` | اشتراط HTTPS |
| `AUTH_COOKIE_SAME_SITE` | `strict` | سياسة SameSite |
| `ADMIN_EMAIL` | مطلوب لـ `cmd/admin` | بريد المسؤول الجديد |
| `ADMIN_PASSWORD` | مطلوب لـ `cmd/admin` | كلمة مرور 12 بايت على الأقل وحتى 72 بايت |
| `ADMIN_NAME` | `Administrator` | اسم المسؤول |

قيود التحقق: `JWT_SECRET` لا يقل عن 32 بايت ولا يساوي القيمة النموذجية، و`JWT_REFRESH_EXPIRATION` أطول من `JWT_ACCESS_EXPIRATION`، وقيم الحد والجسم موجبة، وكلمة مرور المسؤول بين 12 و72 بايت، والاسم حتى 100 محرف، والبريد حتى 255 محرفًا.

## مرجع الواجهة البرمجية

كل الردود تغلّف الحمولة في `{"success": true, "data": ...}` أو `{"success": false, "error": "..."}`.

| الطريقة والمسار | المصادقة | الوصف |
|---|---|---|
| `GET /health` | لا | فحص الصحة، خارج نطاق تحديد المعدل |
| `POST /api/v1/auth/register` | لا | إنشاء حساب وضبط ملف التحديث |
| `POST /api/v1/auth/login` | لا | تسجيل الدخول وإرجاع رمز الوصول |
| `POST /api/v1/auth/refresh` | ملف التحديث | تدوير الجلسة مرة واحدة |
| `POST /api/v1/auth/logout` | ملف التحديث | إبطال العائلة ومسح الملف |
| `GET /api/v1/users/me` | Bearer | ملف المستخدم الحالي |
| `GET /api/v1/tasks` | Bearer | مهام المستخدم الحالي |
| `POST /api/v1/tasks` | Bearer | إنشاء مهمة |
| `GET /api/v1/tasks/{taskID}` | Bearer | قراءة مهمة مملوكة |
| `PUT /api/v1/tasks/{taskID}` | Bearer | تحديث مهمة مملوكة |
| `DELETE /api/v1/tasks/{taskID}` | Bearer | حذف مهمة مملوكة |
| `GET /api/v1/admin/users` | Bearer + دور مسؤول | سرد المستخدمين |
| `GET /api/v1/admin/tasks` | Bearer + دور مسؤول | سرد كل المهام |
| `GET /api/v1/admin/users/{userID}/tasks` | Bearer + دور مسؤول | مهام مستخدم محدّد |
| `PUT /api/v1/admin/users/{userID}/promote` | Bearer + دور مسؤول | ترقية مستخدم إلى مسؤول |

المخطط الكامل للحقول والرموز في [docs/openapi.yaml](docs/openapi.yaml)، والشرح العربي التفصيلي في [docs/ar/README.md](docs/ar/README.md).

## التحقق

```sh
make fmt-check
make vet
make test                       # go test -race -coverprofile=coverage.out ./...
go build ./cmd/...
cd frontend && npm test && npm run build && npm run test:e2e
```

مجموعة التكامل التي تحتاج خدمات:

```sh
GO_DB_INTEGRATION_DATABASE_URL='postgres://postgres:...@localhost:5432/aegis_test?sslmode=disable' \
GO_DB_INTEGRATION_REDIS_URL='redis://localhost:6379/0' \
go test -race -count=1 ./internal/integration
```

نُفّذ في 2025-03-13 على Linux x86-64 مع Go 1.27.4 وNode 26.13.1:

```text
gofmt + go vet                   نجاح
go test -race -count=1 ./...     نجاح جميع الحزم؛ 59 اختبار وحدة
                                 6 اختبارات تكامل متخطاة لغياب متغيّرات الخدمات
go build ./cmd/...               نجاح
cd frontend && npm test          10 ناجحة، 0 فاشلة
npm run build                    1937 وحدة، index-BWcxXpxC.js بحجم 399.19 kB
                                 (128.48 kB بعد gzip)
```

لم يُشغَّل اختبار Playwright ولا بناء الحاوية محليًا في هذا التشغيل؛ يشغّلهما CI. وكانت هناك جلسة سابقة موثّقة في المستودع شغّلت اختبارات التكامل مقابل PostgreSQL 18 وValkey 9 ونجحت فيها الاختبارات الستة.

بلغت التغطية الإجمالية للتعليمات في هذا التشغيل 44.0% لأن `cmd/*` و`internal/domain` و`internal/infra/db` و`internal/repository` والشيفرة المولَّدة بلا اختبارات؛ وهذا مُبلَّغ عنه لا مُقرَّب.

## استكشاف الأخطاء

- **`JWT_SECRET must be at least 32 bytes`**: ولّد قيمة عبر `openssl rand -hex 32` وضعها في البيئة أو `.env` المحلي. القيمة النموذجية مرفوضة صراحةً.
- **401 عند `refresh`**: ملف التحديث غائب أو منتهٍ أو سبق تدويره. إعادة استخدام رمز مستهلك تُبطل العائلة اللاحقة عمدًا، فسجّل الدخول من جديد.
- **403 عند `refresh` أو `logout`**: الـ`Origin` ليس في قائمة CORS الدقيقة ولا يطابق مضيف الطلب، أو أن `SameSite=None` مستخدم دون `Secure` وOrigin صريح.
- **429**: تجاوز حد النافذة الثابتة. و**503**: تعذّر الوصول إلى Redis مع `RATE_LIMIT_FAIL_OPEN=false`، وهو الافتراضي المغلق.
- **415 أو 400 على JSON**: يجب إرسال `Content-Type: application/json`، ورفض الحقول غير المعروفة وJSON الزائد مقصود.
- **413**: تجاوز `REQUEST_MAX_BODY_BYTES`.
- **403 على مسارات المسؤول**: الدور يُقرأ من قاعدة البيانات في كل طلب؛ رقِّ الحساب عبر `cmd/admin` أو مسار الترقية، ولا تعتمد على ادعاء داخل الرمز.
- **فشل الترحيلات**: تأكد من `DATABASE_URL` ومن تثبيت `migrate`، ثم `make migrate-up`. تراجع الترحيل `000004` يُسقط الفهرس والقيد لكنه لا يعيد بناء قيم البريد أو الدور السابقة.
- **الواجهة لا تصل إلى `/api`**: خادم Vite على `:3000` يمرّر الطلبات إلى الواجهة الخلفية؛ شغّل الاثنين عبر `make dev` أو استخدم `npm run dev` مع `go run ./cmd/api`.
- **اختبارات التكامل متخطاة**: هذا متوقع دون `GO_DB_INTEGRATION_DATABASE_URL` و`GO_DB_INTEGRATION_REDIS_URL`.
- **`make lint` يفشل**: يتطلب `golangci-lint` مثبّتًا بشكل منفصل؛ CI يستخدم `go vet`.

## الحدود المعروفة

- تنسيق جلسة المتصفح له تغطية وحدة حتمية وتدفّق Playwright واحد بمحاكاة؛ لا يوجد اختبار طرفي حقيقي بمتصفحات متعددة.
- التحديث والخروج الموثّقان بملف الارتباط يعتمدان على SameSite والتحقق الدقيق من Origin بدل رمز CSRF مزدوج الإرسال. النشر الذي لا يستطيع استخدام ضوابط المتصفح هذه ينبغي أن يضيف رمز CSRF قبل توسيع السياسة.
- كشف إعادة الاستخدام يُبطل العائلة المتأثرة، لكن لا توجد لوحة مشغّل لأحداث إعادة الاستخدام ولا تدفّق لتغيير كلمة المرور.
- تراجع الترحيل `000004` يُسقط الفهرس وقيد الدور لكنه لا يستطيع إعادة بناء قيم البريد أو الدور قبل التطبيع.
- محدّد المعدل عدّاد نافذة ثابتة، وليس خوارزمية نافذة منزلقة.
- لا تحقق من البريد ولا إعادة تعيين كلمة المرور ولا MFA ولا حذف حساب.
- `make lint` يحتاج `golangci-lint` مثبّتًا منفصلًا؛ CI يستخدم `go vet`.

## خارطة الطريق (غير مُنفَّذة)

- تغطية E2E حقيقية بمتصفحات متعددة ووضع رمز CSRF.
- تدفّقات تغيير كلمة المرور وإعادة تعيينها والتحقق من البريد.
- تحديد معدل بنافذة منزلقة وميزانيات لكل مسار.
- سجل تدقيق للمسؤول عن إعادة الاستخدام وتغييرات الدور.
- واجهة لعرض عائلات التحديث وإبطالها لمالك الحساب.
- أنواع عميل مولَّدة من OpenAPI بدل الأنواع المكتوبة يدويًا.
- معيار حمل لمسارات المصادقة والمهام.

## الترخيص

MIT. راجع [LICENSE](LICENSE).

## روابط

- [English README](README.md)
- [عقد OpenAPI](docs/openapi.yaml)
- [المرجع العربي التفصيلي](docs/ar/README.md)
- [الترخيص](LICENSE)

---

<p dir="rtl" align="right">
  جزء من محفظة <strong>Negative</strong>.
  <br>
  <a href="README.md">English</a> | <strong>العربية</strong>
</p>
