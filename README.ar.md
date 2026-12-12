<div align="center">

<p align="center"><img src="assets/brand/product.svg" alt="Aegis" width="64" height="64"></p>

# Aegis

<p>
  <img alt="Go 1.26.3" src="https://img.shields.io/badge/GO-1.26.3-00ADD8?style=for-the-badge&logo=go&logoColor=white&labelColor=05070a">
  <img alt="React 18" src="https://img.shields.io/badge/REACT-18-61DAFB?style=for-the-badge&logo=react&logoColor=white&labelColor=05070a">
  <img alt="Tests: 68 Go + 10 frontend" src="https://img.shields.io/badge/TESTS-68_GO_%2B_10_FRONTEND-39c5cf?style=for-the-badge&labelColor=05070a">
  <img alt="License MIT" src="https://img.shields.io/badge/LICENSE-MIT-2ea043?style=for-the-badge&labelColor=05070a">
  <img alt="CI" src="https://github.com/Sifr-Dev/Aegis/actions/workflows/ci.yml/badge.svg">
</p>

<p dir="rtl" align="right">
  <a href="README.md">English</a> | <strong>العربية</strong>
</p>

</div>

أيجيس خدمة REST مكتوبة بلغة Go مع عميل React لإدارة الحسابات وتسجيل الدخول
والمهام الفردية وإشراف المسؤولين. وهي نموذج عامل للجوانب التي يسهل الخطأ فيها في
المصادقة: رموز JWT مقيّدة بالغرض، وعائلات جلسات محفوظة في Redis، وتدوير رمز
تحديث لمرة واحدة مع إبطال عند إعادة الاستخدام، وملف تعريف ارتباط HttpOnly،
وحدود صريحة لـ CORS والوكيل الموثوق، وعميل متصفح يبقي رمز الوصول خارج التخزين.
تستهدف مهندسي الخلفية الذين يريدون خدمة صغيرة يمكن قراءتها من طرف إلى طرف قبل
تكييف شكلها لمنتجهم. وليست مزوّدة هوية، ولم تخضع لتدقيق أمني.

## التثبيت

```sh
go install github.com/Sifr-Dev/Aegis/cmd/api@latest
```

يثبّت الأمر الخدمة باسم `Aegis` داخل `$(go env GOPATH)/bin`. اسم الخدمة في
السجلات وفي ادعاءات JWT هو `aegis-api`. أمر إنشاء المسؤول حزمة منفصلة:

```sh
go install github.com/Sifr-Dev/Aegis/cmd/admin@latest
```

تحتاج أيجيس إلى PostgreSQL وRedis وإعداد بيئة صالح قبل أن تبدأ. يوفّر البدء
السريع أدناه الثلاثة.

## الواجهة الأمامية

عميل React تطبيق Vite داخل `frontend/`. ابنِه من المصدر:

```sh
cd frontend
npm ci --ignore-scripts
npm run build
```

الناتج هو `frontend/dist`. يقدّم الملف التنفيذي لـ Go هذا الدليل عندما يكون
موجودًا تحت دليل العمل، مع رجوع إلى `index.html` لمسارات العميل. شغّل `Aegis`
من جذر المستودع بعد بناء الواجهة:

```sh
cd /path/to/Aegis
Aegis
```

إذا غاب `frontend/dist` يبدأ الملف التنفيذي بواجهة برمجية فقط. الأصول ليست
مضمّنة داخل الملف التنفيذي، لذلك يحتاج نقل الملف إلى مضيف آخر إلى نقل شجرة
`frontend/dist` أو بنائها بجانب دليل العمل. أثناء التطوير يقدّم `npm run dev`
العميل على المنفذ 3000 ويمرّر `/api` و`/health` إلى الواجهة البرمجية على
المنفذ 8080.

## المتطلبات

- Go 1.26 أو أحدث.
- Node 22 أو أحدث للواجهة الأمامية.
- PostgreSQL 14 أو أحدث.
- Redis 7 أو أحدث.
- أداة `migrate` من golang-migrate لتطبيق المخطط.

Docker وDocker Compose اختياريان. يستخدم البدء السريع حاويتين عبر `docker run`
لقاعدة البيانات وRedis، ثم يشغّل الواجهة البرمجية على المضيف.

## البدء السريع

نُفِّذت الأوامر التالية على PostgreSQL 17 وRedis 7 على Linux. تستمع الواجهة
البرمجية في هذا المثال إلى المنفذ 18091 لتجنّب خدمة أخرى تشغل المنفذ 8080.
غيّر `HTTP_PORT` والروابط معًا إذا اخترت منفذًا آخر.

```sh
git clone https://github.com/Sifr-Dev/Aegis.git
cd Aegis

docker run -d --name aegis-postgres \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=aegis_db \
  -p 127.0.0.1:55432:5432 \
  postgres:17-alpine

docker run -d --name aegis-redis \
  -p 127.0.0.1:56379:6379 \
  redis:7-alpine

migrate -path migrations \
  -database 'postgres://postgres:postgres@127.0.0.1:55432/aegis_db?sslmode=disable' up

cd frontend
npm ci --ignore-scripts
npm run build
cd ..

export APP_NAME=aegis-api
export APP_VERSION=0.1.0
export APP_ENV=local
export LOG_LEVEL=info
export HTTP_PORT=18091
export HTTP_READ_TIMEOUT=10s
export HTTP_WRITE_TIMEOUT=15s
export HTTP_SHUTDOWN_TIMEOUT=10s
export DATABASE_URL='postgres://postgres:postgres@127.0.0.1:55432/aegis_db?sslmode=disable'
export REDIS_URL='redis://127.0.0.1:56379/0'
export JWT_SECRET='quickstart-secret-with-at-least-32-bytes'
export JWT_ISSUER=aegis-api
export JWT_AUDIENCE=aegis-api-client
export JWT_ACCESS_EXPIRATION=15m
export JWT_REFRESH_EXPIRATION=168h
export CORS_ALLOWED_ORIGINS='http://localhost:3000,http://localhost:5173'
export RATE_LIMIT_MAX_REQUESTS=100
export RATE_LIMIT_WINDOW=1m
export RATE_LIMIT_FAIL_OPEN=false
export RATE_LIMIT_SCOPE=api
export REQUEST_MAX_BODY_BYTES=1048576
export AUTH_COOKIE_NAME=refresh_token
export AUTH_COOKIE_PATH=/api/v1/auth
export AUTH_COOKIE_SECURE=false
export AUTH_COOKIE_SAME_SITE=strict

go install .
Aegis
```

يثبّت `go install .` الملف التنفيذي نفسه من نسخة المستودع. إذا لم يكن
`$(go env GOPATH)/bin` داخل `PATH`، شغّل `$(go env GOPATH)/bin/Aegis` بدلًا من
ذلك.

في طرفية ثانية، سجّل مستخدمًا ثم استدعِ مسارًا محميًا:

```sh
curl -s -c cookies.txt -X POST http://127.0.0.1:18091/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"name":"Quick Start","email":"quickstart@example.com","password":"secret123"}'

TOKEN=$(curl -s -X POST http://127.0.0.1:18091/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"quickstart@example.com","password":"secret123"}' \
  | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["access_token"])')

curl -s -X POST http://127.0.0.1:18091/api/v1/tasks \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"title":"Ship Aegis docs"}'

curl -s http://127.0.0.1:18091/api/v1/tasks -H "Authorization: Bearer $TOKEN"
```

رمز الوصول في `data.access_token`. لا يظهر رمز التحديث في جسم JSON، بل هو ملف
تعريف الارتباط HttpOnly المحفوظ في `cookies.txt`. يستبدل
`POST /api/v1/auth/refresh` ملف الارتباط دون تمديد الانتهاء المطلق لعائلة
الجلسة.

أنشئ مسؤولًا صراحةً. لا ينشئ بدء التشغيل حسابًا ولا يرقّي حسابًا موجودًا:

```sh
DATABASE_URL='postgres://postgres:postgres@127.0.0.1:55432/aegis_db?sslmode=disable' \
ADMIN_EMAIL='owner@example.com' \
ADMIN_PASSWORD='admin-password-123' \
ADMIN_NAME='Owner' \
go run ./cmd/admin
```

عقد HTTP الكامل في [`docs/openapi.yaml`](docs/openapi.yaml). تخطيط الحزم ومسار
الطلب ونموذج الحالة في [`docs/architecture.md`](docs/architecture.md). والنسخ
العربية من المستندات العميقة في [`docs/ar/`](docs/ar/).

## التحقق

```sh
go test ./...
go vet ./...
cd frontend && npm test && npm run build
```

تضم مجموعة Go ‏62 اختبارًا تعمل دون خدمات خارجية و6 اختبارات تكامل تحتاج
PostgreSQL وRedis. وتضم مجموعة الواجهة الأمامية 10 اختبارات Node. النتائج
الحالية والتغطية والأجزاء التي لا تغطيها الاختبارات في
[`docs/verification.md`](docs/verification.md).

## ما لا يفعله

- لا تحقق بالبريد، ولا استعادة كلمة المرور، ولا تغييرها، ولا مصادقة متعددة
  العوامل، ولا حذف حساب.
- لا رمز CSRF مزدوج الإرسال. تعتمد مصادقة ملف الارتباط على SameSite والتحقق
  الدقيق من `Origin`.
- لا سجل تدقيق للمسؤول عن أحداث إعادة الاستخدام أو تغييرات الدور.
- لا واجهة لعرض عائلات التحديث أو إبطالها لمالك الحساب.
- لا OAuth ولا OpenID Connect ولا SAML ولا نموذج متعدد المستأجرين.
- لا أنواع عميل مولَّدة من OpenAPI، بل أنواع TypeScript مكتوبة يدويًا.
- لا قياس أداء تحت الحمل لمسارات المصادقة والمهام.
- لا تدقيق أمني. اقرأ [`docs/limits.md`](docs/limits.md) قبل تكييف الخدمة.

<p align="center"><picture><source media="(prefers-color-scheme: light)" srcset="assets/brand/lockup-horizontal-light.svg"><img src="assets/brand/lockup-horizontal-dark.svg" alt="Sifr" width="240"></picture><br><sub><a href="https://sifr.is-a.dev/p/aegis/">Aegis</a> · part of <a href="https://sifr.is-a.dev">Sifr</a> · <a href="assets/brand/README.md">Brand assets</a></sub></p>

## الترخيص

MIT. راجع [LICENSE](LICENSE).
