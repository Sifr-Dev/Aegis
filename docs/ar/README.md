<p dir="rtl" align="right">
  <a href="../../README.md">English README</a> | <a href="../../README.ar.md">العربية README</a> | <strong>مرجع عربي</strong>
</p>

# مرجع Aegis التقني

هذا المستند شرح عربي تفصيلي لعقد HTTP وسلوك المصادقة والإعداد في Aegis. المخطط الآلي الكامل موجود في [docs/openapi.yaml](../openapi.yaml)، وهذا المستند يوضّحه دون أن يضيف حقولًا أو مسارات غير موجودة في الشيفرة.

## نموذج الرد

كل الردود JSON بالشكل التالي:

```json
{ "success": true, "data": { } }
```

```json
{ "success": false, "error": "message" }
```

ويُعاد `204 No Content` عند الخروج وحذف المهمة، دون جسم.

## دورة المصادقة

1. `POST /api/v1/auth/register` ينشئ الحساب ويعيد `201` مع `access_token` وبيانات المستخدم، ويضبط ملف تعريف ارتباط للتحديث.
2. `POST /api/v1/auth/login` يعيد `200` مع رمز وصول جديد وملف تحديث جديد.
3. رمز الوصول يُرسل في الترويسة `Authorization: Bearer <token>` للمسارات المحمية.
4. `POST /api/v1/auth/refresh` يقرأ ملف التحديث فقط، ويدوّر JTI الحالي مرة واحدة، ويعيد رمز وصول جديدًا وملف تحديث جديدًا.
5. `POST /api/v1/auth/logout` يُبطل عائلة الجلسة ويمسح ملف الارتباط، ويعيد `204`.

### خصائص الرموز

- HS256 فقط.
- الادعاءات: `token_use` و`sid` و`jti` والمُصدر والجمهور والموضوع و`iat` و`nbf` و`exp`.
- رمز التحديث مرفوض في المسارات المحمية.
- لكل عائلة جلسة انتهاء مطلق لا يمدّده الدوران.
- إعادة استخدام رمز تحديث مستهلك تُبطل العائلة اللاحقة.
- الدور يُحلّ من قاعدة البيانات في كل طلب إداري، لا من ادعاء داخل الرمز.

### ملف تعريف الارتباط

- HttpOnly ومقصور على المضيف.
- المسار الافتراضي `/api/v1/auth`.
- `SameSite` افتراضيًا `strict`؛ و`None` يتطلب `Secure` وOrigin صريحًا.
- لا يظهر رمز التحديث في أي جسم JSON.

### تنسيق المتصفح

يحفظ العميل رمز الوصول في الذاكرة فقط، ويستعيد الجلسة عند إعادة التحميل عبر ملف التحديث. وتتشارك الطلبات المتزامنة عملية تحديث واحدة داخل التبويب، وتتنسّق التبويبات عبر Web Locks و`BroadcastChannel`. الاختبارات العشرة في `frontend/src/api/session.test.mjs` تغطي هذه السلوكيات.

## المسارات

| الطريقة | المسار | المصادقة | جسم الطلب | الاستجابة |
|---|---|---|---|---|
| `GET` | `/health` | لا | — | `{"status":"ok"}` |
| `POST` | `/api/v1/auth/register` | لا | `name`, `email`, `password` | `201` + `AuthEnvelope` |
| `POST` | `/api/v1/auth/login` | لا | `email`, `password` | `200` + `AuthEnvelope` |
| `POST` | `/api/v1/auth/refresh` | ملف التحديث | — | `200` + `AuthEnvelope` |
| `POST` | `/api/v1/auth/logout` | ملف التحديث | — | `204` |
| `GET` | `/api/v1/users/me` | Bearer | — | `User` |
| `GET` | `/api/v1/tasks` | Bearer | — | قائمة `Task` |
| `POST` | `/api/v1/tasks` | Bearer | `title`, `description?`, `due_date?` | `201` + `Task` |
| `GET` | `/api/v1/tasks/{taskID}` | Bearer | — | `Task` |
| `PUT` | `/api/v1/tasks/{taskID}` | Bearer | `title?`, `description?`, `status?`, `due_date?` | `Task` |
| `DELETE` | `/api/v1/tasks/{taskID}` | Bearer | — | `204` |
| `GET` | `/api/v1/admin/users` | Bearer + مسؤول | — | قائمة `User` |
| `GET` | `/api/v1/admin/tasks` | Bearer + مسؤول | — | قائمة `Task` |
| `GET` | `/api/v1/admin/users/{userID}/tasks` | Bearer + مسؤول | — | `{ user_id, tasks }` |
| `PUT` | `/api/v1/admin/users/{userID}/promote` | Bearer + مسؤول | — | `User` |

### حقول المستخدم

`id` (UUID)، `name`، `email`، `role` (`user` أو `admin`)، `created_at`، `updated_at`. لا يُعاد `password_hash` أبدًا.

### حقول المهمة

`id` (UUID)، `user_id`، `title` (1–255 محرفًا)، `description` (حتى 1000 محرف)، `status`، `due_date`، `created_at`، `updated_at`. الحالات المسموحة: `pending` و`in_progress` و`completed`.

### أخطاء شائعة

| الرمز | الحالة |
|---|---|
| `400` | جسم غير صالح أو حقل غير معروف أو UUID غير صالح |
| `401` | رمز وصول غائب أو منتهٍ، أو جلسة تحديث غير صالحة |
| `403` | دور غير كافٍ، أو Origin غير مسموح، أو سياسة ملف ارتباط |
| `404` | مهمة أو مستخدم غير موجود |
| `409` | بريد مسجّل مسبقًا |
| `413` | تجاوز حد الجسم |
| `415` | نوع محتوى غير `application/json` |
| `429` | تجاوز حد المعدل، مع `Retry-After` |
| `503` | تعذّر Redis مع سياسة الفشل المغلق |

## الإعداد

| المتغيّر | الافتراضي | ملاحظات |
|---|---|---|
| `APP_NAME` | مطلوب | `aegis-api` |
| `APP_VERSION` | مطلوب | إصدار الخدمة |
| `APP_ENV` | مطلوب | `local`, `dev`, `prod` |
| `LOG_LEVEL` | مطلوب | `debug`, `info`, `warn`, `error` |
| `HTTP_PORT` | مطلوب | المنفذ |
| `HTTP_READ_TIMEOUT` | مطلوب | مهلة القراءة |
| `HTTP_WRITE_TIMEOUT` | مطلوب | مهلة الكتابة |
| `HTTP_SHUTDOWN_TIMEOUT` | مطلوب | مهلة الإغلاق |
| `DATABASE_URL` | مطلوب | PostgreSQL |
| `DB_MAX_CONNS` | `10` | — |
| `DB_MIN_CONNS` | `2` | — |
| `DB_MAX_CONN_IDLE_TIME` | `15m` | — |
| `DB_MAX_CONN_LIFETIME` | `1h` | — |
| `REDIS_URL` | مطلوب | Redis |
| `JWT_SECRET` | مطلوب | 32 بايت على الأقل، وليس القيمة النموذجية |
| `JWT_ISSUER` | `aegis-api` | — |
| `JWT_AUDIENCE` | `aegis-api-client` | — |
| `JWT_ACCESS_EXPIRATION` | مطلوب | يجب أن يكون أقصر من التحديث |
| `JWT_REFRESH_EXPIRATION` | مطلوب | انتهاء مطلق للعائلة |
| `CORS_ALLOWED_ORIGINS` | فارغ | أصول دقيقة مفصولة بفواصل |
| `RATE_LIMIT_MAX_REQUESTS` | `100` | — |
| `RATE_LIMIT_WINDOW` | `1m` | — |
| `RATE_LIMIT_FAIL_OPEN` | `false` | الفشل المغلق افتراضيًا |
| `RATE_LIMIT_SCOPE` | `api` | نطاق المفاتيح |
| `TRUSTED_PROXY_CIDRS` | فارغ | وكلاء موثوقون |
| `REQUEST_MAX_BODY_BYTES` | `1048576` | — |
| `AUTH_COOKIE_NAME` | `refresh_token` | — |
| `AUTH_COOKIE_PATH` | `/api/v1/auth` | — |
| `AUTH_COOKIE_SECURE` | `false` | اجعله `true` خلف HTTPS |
| `AUTH_COOKIE_SAME_SITE` | `strict` | `None` يتطلب `Secure` وOrigin |
| `ADMIN_EMAIL` | مطلوب لـ `cmd/admin` | — |
| `ADMIN_PASSWORD` | مطلوب لـ `cmd/admin` | 12–72 بايت |
| `ADMIN_NAME` | `Administrator` | حتى 100 محرف |

يمكن لملف `.env` المحلي ملء القيم الناقصة في بيئة غير إنتاجية فقط. القيم المحقونة تتقدّم عليه، و`APP_ENV=prod` يمنع قراءة الملف أصلًا.

## سلسلة الوسائط

1. `ClientIPMiddleware` — يحسب عنوان العميل، ولا يثق بترويسات التمرير إلا من CIDR مسموح.
2. `Recoverer` — يحوّل الذعر إلى `500` بدل إسقاط الخادم.
3. `Compress(5)` — ضغط الاستجابات.
4. `RequestLogger` — تسجيل الطلبات.
5. CORS — يُثبَّت فقط عند قائمة سماح غير فارغة، لأن القائمة الفارغة في `go-chi/cors` تعني السماح للجميع.
6. محدد المعدل داخل `/api/v1` فقط؛ `/health` خارج نطاقه.
7. `AuthMiddleware` ثم `AdminMiddleware` للمجموعات المحمية.

## الترحيلات وsqlc

```sh
make migrate-up
make migrate-down        # تراجع خطوة واحدة
make migrate-create NAME=add_something
make sqlc
```

تُطبَّق الترحيلات في CI، ويُشغَّل `sqlc generate` ثم يُتحقق من عدم وجود فرق في `internal/repository/dbgen`، ما يكشف انحراف الشيفرة المولَّدة عن الاستعلامات.

## الاختبارات

```sh
make fmt-check
make vet
make test
cd frontend && npm test && npm run build && npm run test:e2e
```

اختبارات التكامل تحتاج خدمات حقيقية:

```sh
GO_DB_INTEGRATION_DATABASE_URL='postgres://postgres:postgres@localhost:5432/aegis_test?sslmode=disable' \
GO_DB_INTEGRATION_REDIS_URL='redis://localhost:6379/0' \
go test -race -count=1 ./internal/integration
```

دون هذين المتغيّرين تُتخطى اختبارات التكامل الستة، وهو السلوك المتوقع.

## ملاحظات تشغيلية

- لا تُنشئ الخدمة مسؤولًا ولا ترقّي حسابًا عند بدء التشغيل؛ استخدم `cmd/admin` صراحةً.
- الحد الأقصى لكلمة مرور bcrypt هو 72 بايت، والتحقق يمنع تجاوزه.
- تراجع الترحيل `000004` يُسقط الفهرس وقيد الدور لكنه لا يعيد بناء القيم السابقة.
- محدّد المعدل نافذة ثابتة، لا نافذة منزلقة.
- لا يوجد تحقق بريد أو إعادة تعيين كلمة مرور أو MFA أو حذف حساب.

---

<p align="right">
  <a href="../../README.ar.md">العربية README</a> | <a href="../../README.md">English README</a>
</p>
