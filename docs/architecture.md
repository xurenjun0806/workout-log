# アーキテクチャ・開発ガイド

> 調査時点: 2026-11-12。要件側は [requirements.md](./requirements.md)、問題点は [improvements.md](./improvements.md)。

## 1. 技術スタック

| 区分 | 採用 |
|---|---|
| 言語 | Go 1.25.1(`go.mod` / Dockerfile で固定) |
| Web | Echo v4.13.4 |
| DB | MySQL 8.4 / `database/sql` + `go-sql-driver/mysql`(ORM・クエリビルダなし、生SQL) |
| ID | ULID(`oklog/ulid/v2`) |
| 入力検証 | `go-playground/validator/v10` |
| 設定 | `godotenv`(`.env`) |
| テスト | `testify`(assert) |
| 実行環境 | docker-compose(web + mysql) |

## 2. ディレクトリ構成

リポジトリルートはモノレポ想定だが、現在は `backend/` のみ。

```
workout-log/
├ README.md                 "# モノレポ" の1行のみ
├ docs/                     このドキュメント群
└ backend/                  Goモジュール github.com/xurenjun0806/workout-log/backend
  ├ cmd/api/main.go                       エントリポイント(DI・サーバ起動)
  ├ domain/aggregates/
  │  ├ exercise/                          種目集約(Exercise, エラー, テスト)
  │  └ workout/                           ワークアウト集約(Session/Item/Set/Tag)
  ├ usecase/exercise/                     種目ユースケース + Repository IF
  ├ interfaces/rest/
  │  ├ helper.go                          ResponseError, IsRequestValid, Map
  │  ├ middleware/timeout.go              リクエストcontextにタイムアウト付与
  │  ├ exercise/                          handler / request / response
  │  └ workout/workout_handler.go         ※未配線
  ├ infrastructure/
  │  ├ id/id.go                           ULID採番
  │  └ repositories/
  │     ├ errors.go                       ErrExistsExercise
  │     └ db/adapter/mysql/exercise_repository.go
  ├ workout-log.sql                       初期スキーマ(compose起動時に自動投入)
  ├ Makefile / Dockerfile / docker-compose.yml / .env.example
  └ README.md                             アーキテクチャメモ
```

## 3. レイヤー構成(オニオンアーキテクチャ)

依存方向は外 → 内。

```
interfaces/rest  ─┐
                  ├→ usecase ─→ domain
infrastructure   ─┘
```

| レイヤー | 責務 | 現状の実態 |
|---|---|---|
| `domain` | エンティティ・ドメインルール | 純粋(外部依存なし)。ただし workout 集約には `json`/`validate` タグが残っている |
| `usecase` | ユースケース、永続化の呼び出し | **Repository インターフェースはここで定義**(backend/README は「domainに置く」と記載 → 実態と食い違い) |
| `interfaces/rest` | HTTP ↔ ユースケース変換 | ハンドラが使うUseCase IFはハンドラ側で定義(Goの「利用側でIF定義」流儀) |
| `infrastructure` | DB等の実装 | リポジトリ実装は `db/adapter/mysql/`。`db/db.go` は空ファイル |

### リクエストの流れ(種目作成の例)

```
POST /exercises
 → middleware.SetRequestContextWithTimeout   (ctxに30秒タイムアウト)
 → ExerciseHandler.Create                    (Bind → validator → usecase呼び出し)
 → UseCase.CreateExercise                    (exercise.NewExercise でドメイン生成)
 → ExerciseRepository.Create                 (ULID採番 → INSERT → e.ID に反映)
 → toExerciseResponse → 201 JSON
```

## 4. コーディング規約・慣習(既存コードから読み取れるもの)

新規コードは既存に合わせる。

- **ドメインモデルに `json` タグを付けない方針**。コミット `ドメインモデルに直接json定義するのをやめて…` で request/response 構造体への変換方式に移行済み(`exercise_request.go` / `exercise_response.go`、変換関数 `toExerciseResponse`)。workout 集約は旧方式のままで、これから直す対象。
- ドメインのコンストラクタは `NewXxx(...) (*Xxx, error)`。不正値は `errors.go` のセンチネルエラーを返す。
- ID型は `type ExerciseID string` のように型を分ける。ID採番はインフラ層(リポジトリ)で行う。
- リポジトリは `context.Context` を第一引数に取る。
- ハンドラは `rest.ResponseError{Message}` でエラーを返し、ステータスは各パッケージの `getStatusCode(err)` で決める。
- 日本語コミットメッセージ。コメントは日本語。
- ファイル名は `<集約>_<役割>.go`(`exercise_handler.go`, `exercise_usecase.go`)。

## 5. 開発手順

### 前提
Go 1.25.1+、Docker。

### ローカル実行(DBだけコンテナ)
```bash
cd backend
cp .env.example .env          # 値を編集。DATABASE_HOST=localhost
docker compose up -d mysql    # 初回に workout-log.sql が自動投入される
make run                      # fmt → vet → tidy → go run ./cmd/api
```

`docker compose up`(web含む)は現状**そのままでは動かない**。`config.json` マウント不備・`DATABASE_HOST` 不整合など(→ improvements.md I-05)。

### Makefile ターゲット

| ターゲット | 内容 |
|---|---|
| `make run` / `make build` | **先に `verify`(fmt + vet + tidy)を実行**。`go.mod`/`go.sum`/ソースを書き換える副作用あり |
| `make test` | `go test -race -count=1 ./...` |
| `make cover` | カバレッジ(`coverage.out`) |
| `make fmt` / `vet` / `tidy` / `clean` | 各種 |

### 動作確認の例
```bash
curl -X POST localhost:9090/exercises \
  -H 'Content-Type: application/json' \
  -d '{"name":"Squat","body_part":"Legs","description":"Compound lift"}'
curl localhost:9090/exercises/<id>
```

### 現状の検証結果(2026-11-12)
- `go build ./...` / `go vet ./...` / `go test ./...` はいずれも成功(テストは exercise ドメインの2件のみ)。
- DB結合の実動作(compose起動・APIの実リクエスト)は未検証。

## 6. 修正作業時の注意

- 実装はオーナーが行う(Go学習目的)。Claudeはレビュー・ヒント・設計相談を担当し、頼まれない限りコードを代わりに書かない。進め方は [tasks.md](./tasks.md)。
- 変更前に [improvements.md](./improvements.md) の該当項目を確認し、完了したら状態を更新する。
- 仕様が曖昧な機能(ワークアウトAPIの形、削除仕様など)は [requirements.md](./requirements.md) の「確認事項」をオーナーに確認してから実装する。
- 新しい集約を追加するときは、種目(exercise)の層構成(domain / usecase / rest の request・response / mysql repository)をそのまま踏襲する。
- コミット・pushはオーナーの指示があるまで行わない。
