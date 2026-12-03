<div dir="rtl" align="right">

[English](../verification.md) | **العربية**

# التحقق

تسجّل هذه الصفحة الفحوص التي أُجريت على الشجرة الحالية في 2026-12-02. كانت
البيئة Linux amd64 مع Go 1.27.4 وNode 26.13.1 وnpm 12.2.3 وDocker 29.10.1.
وكان PostgreSQL بالإصدار 17.12 وRedis صورة `redis:7-alpine`.

## Go

التنسيق والتحليل الساكن:

```sh
gofmt -l $(find . -name '*.go' -not -path './frontend/*')
go vet ./...
go build ./...
```

لم يطبع `gofmt` أي ملف. وخرج `go vet` و`go build` بالحالة 0.

المجموعة دون خدمات خارجية:

```sh
go test -count=1 ./...
```

النتيجة: نجح 62 اختبارًا، وتُتجاوز 6 اختبارات تكامل، وفشل 0. الاختبارات المتجاوزة
هي الستة في `internal/integration`، وهي تستدعي `t.Skip` عندما يكون
`GO_DB_INTEGRATION_DATABASE_URL` أو `GO_DB_INTEGRATION_REDIS_URL` فارغًا.

المجموعة مع خدمات حقيقية:

```sh
GO_DB_INTEGRATION_DATABASE_URL='postgres://postgres:postgres@127.0.0.1:55432/aegis_test?sslmode=disable' \
GO_DB_INTEGRATION_REDIS_URL='redis://127.0.0.1:56379/0' \
go test -race -count=1 ./...
```

النتيجة: نجح 68 اختبارًا، وتُتجاوز 0، وفشل 0. وهذه 62 اختبار وحدة زائد 6
اختبارات تكامل مدعومة بخدمات. وتغطي جولة التكامل التسجيل، وتسجيل الدخول،
والتصريح بالدور الحالي، وتدوير التحديث، وإعادة استخدام التحديث، وتسجيل الخروج،
والتحديث المتزامن بفائز واحد، واستمرار الجلسة في Redis، وسكربت التدوير Lua،
وانتهاء حد المعدل، وسلوك الفشل المغلق والمفتوح، وCORS المعتمد على ملفات
الارتباط، وعقد ملف الارتباط.

التغطية من جولة كشف التسابق نفسها، مع متغيرات التكامل أعلاه:

```sh
go test -race -count=1 -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

| الحزمة | تغطية العبارات |
|---|---|
| `config` | 71.0% |
| `internal/delivery/handler` | 37.7% |
| `internal/delivery/handler/middleware` | 74.6% |
| `internal/infra/auth` | 63.3% |
| `internal/infra/db` | 22.2% |
| `internal/usecase` | 64.8% |
| **الإجمالي** | **44.7%** |

الإجمالي منخفض لأن `main.go` و`cmd/admin` و`internal/domain`
و`internal/infra/logger` و`internal/repository` وحزمة `dbgen` المولّدة ليس فيها
عبارات تغطيها الاختبارات. وهذا مسجّل هنا لا مقرَّب إلى أعلى.

## التثبيت والتشغيل

حزمة الجذر هي نقطة دخول الواجهة البرمجية. بُني تثبيت محلي وفُحص:

```sh
go install .
$(go env GOPATH)/bin/Aegis
```

أنتج `go install .` الملف `$(go env GOPATH)/bin/Aegis`. وبدأ الملف التنفيذي،
واتصل بـPostgreSQL وRedis، ووجد `frontend/dist`، واستمع على المنفذ المضبوط.
وأعاد `GET /health` الحالة `200` مع `{"status":"ok"}`.

لم يُستخدم `go install github.com/Sifr-Dev/Aegis@latest` في هذا الفحص. الوسم
الأحدث ما زال `v0.1.0`، وهو أقدم من حزمة الجذر، لذلك يثبّت ذلك الاستعلام الشجرة
الأقدم. وفُحص الفرع الافتراضي المدفوع بدلًا من ذلك:

```sh
GOPROXY=direct go install github.com/Sifr-Dev/Aegis@main
```

جلب ذلك الالتزام على `main`، وأنتج `Aegis`، وبدأ الملف المثبَّت مقابل PostgreSQL
وRedis وأعاد `200` من `/health`. ويلزم وسم جديد قبل أن يختار `@latest` هذه
الشجرة. الوسم قرار إصدار، وليس جزءًا من هذا العمل.

## البدء السريع

نُفّذ البدء السريع في ملفي README مقابل PostgreSQL 17 وRedis 7 على المنفذ 18091.
أنشأت الأوامر الحاويتين، وطبّقت الترحيلات 1 إلى 4، وبنَت الواجهة الأمامية،
وثبّتت الملف التنفيذي، وبدأته.

كانت الطلبات المفحوصة:

| الطلب | النتيجة |
|---|---|
| `GET /` | `200` مع `index.html` المبني، أي أن SPA كان يُقدَّم. |
| `POST /api/v1/auth/register` | غلاف نجاح، بلا رمز تحديث في JSON، وملف ارتباط `refresh_token` موسوم HttpOnly بمسار `/api/v1/auth`. |
| `POST /api/v1/auth/login` | رمز وصول في `data.access_token`. |
| `POST /api/v1/tasks` | المهمة المنشأة في غلاف النجاح. |
| `GET /api/v1/tasks` | المهمة نفسها في القائمة. |
| `GET /api/v1/users/me` | الحساب المسجَّل. |
| `go run ./cmd/admin` | `administrator created: owner@example.com`. |
| `GET /api/v1/admin/users` مع رمز المسؤول | `200`. |

كشف أمر المسؤول أيضًا عيبًا حقيقيًا خلال هذا الفحص. ترك إعداد قاعدة بيانات
جزئي `MaxConnLifetime` عند الصفر، فعامل `pgxpool` كل اتصال جديد كمنتهٍ. ويُبقي
الإصلاح قيم pgxpool الافتراضية عندما يكون إعداد مجمّع صفرًا، مع اختبارين في
`internal/infra/db/postgres_test.go`.

## الواجهة الأمامية

```sh
cd frontend
npm ci --ignore-scripts
npm test
npm run build
npm run test:e2e
```

- ثبّت `npm ci` 139 حزمة، ودقّق 140، وأبلغ عن 0 ثغرات.
- شغّل `npm test` 10 اختبارات Node: نجح 10، وفشل 0.
- حوّل `npm run build` 1937 وحدة. الناتج: `index.html` 0.90 kB،
  و`index-DWlFZFiI.css` 28.63 kB (6.03 kB gzip)، و`index-BWcxXpxC.js`
  399.19 kB (128.48 kB gzip).
- شغّل `npm run test:e2e` تدفق Playwright لتسجيل الدخول ولوحة المعلومات وتسجيل
  الخروج: نجح 1 في 4.0 s.

يحاكي اختبار المتصفح مسارات الواجهة البرمجية. وهو يثبت تنقل العميل وتسمياته
وتدفق تسجيل الخروج، لا جلسة خلفية حية.

## ما لا يغطيه

- لا اختبارات لـ`main.go`، ولا لـ`cmd/admin`، ولا لـ`internal/domain`، ولا
  لـ`internal/infra/logger`، ولا لـ`internal/repository`، ولا لشيفرة sqlc
  المولّدة.
- تحتاج اختبارات التكامل الستة PostgreSQL وRedis ومخططًا عند الإصدار 4. وبدونها
  يبلّغ `go test ./...` الافتراضي عن ستة تجاوزات.
- تدفق Playwright أحادي المتصفح وبمحاكاة. ولا جولة طرفية حقيقية على متصفحات أو
  تبويبات متعددة.
- لم تُشغَّل مهمة حاوية Docker Compose محليًا لأن هذا المضيف لا يملك إضافة
  Compose. وبدلًا من ذلك مُورس الملف التنفيذي نفسه والترحيلات والبناء الثابت
  مباشرة على المضيف.
- لم يُشغَّل قياس أداء تحت الحمل ولا هدف توليد عشوائي ولا محلّل أمني ساكن ولا
  ماسح تبعيات أبعد من `npm audit` أثناء `npm ci`.
- تشغّل CI مهام تنسيق Go وvet وكشف التسابق والبناء؛ ومهمة تكامل PostgreSQL
  وRedis مع كشف انحراف sqlc؛ وبناء الحاوية واختبار الدخان؛ ومهام اختبار الواجهة
  الأمامية وبنائها وPlaywright والتدقيق. ولم تُنفَّذ CI من هذه الصفحة.
</div>
