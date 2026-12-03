# アーキテクチャ・開発ガイド

> 調査時点: 2026-11-12 / **最終更新: 2026-12-03(`main` `28667ac`)**。要件側は [requirements.md](./requirements.md)、問題点は [improvements.md](./improvements.md)。

## 1. 技術スタック

| 区分 | 採用 |
|---|---|
| 言語 | Go 1.27(`go.mod` は `go 1.27`、Dockerfile は `golang:1.27.4-alpine3.24`) |
| Web | Echo v4.16.4 |
| DB | MySQL 8.4 / `database/sql` + `go-sql-driver/mysql`(ORM・クエリビルダなし、生SQL) |
| ID | ULID(`oklog/ulid/v2`) |
| 入力検証 | `go-playground/validator/v10` |
| 設定 | 環境変数(`.env` があれば `godotenv` で読む)。読み取りと検証は自前の `envReader`(`cmd/api/env.go`) |
| ログ | 標準の `log/slog` |
| テスト | `testify`(`assert` / `require`) |
| 実行環境 | docker-compose(web + mysql) |

## 2. ディレクトリ構成

リポジトリルートはモノレポ想定だが、現在は `backend/` のみ。

```
workout-log/
├ README.md                 "# モノレポ" の1行のみ
├ docs/                     このドキュメント群
└ backend/                  Goモジュール github.com/xurenjun0806/workout-log/backend
  ├ cmd/api/
  │  ├ main.go                            エントリポイント(`main` はログ出力と終了コードだけ。`run()` が起動処理・DI)
  │  ├ config.go                          アプリ固有の設定(config構造体、キー名、既定値、loadEnvConfig)
  │  ├ env.go                             汎用の環境変数読み取り(envReader)と検証ルール(between / atLeast)
  │  └ *_test.go                          config / env のテスト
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
  ├ test/apiTest.http                     動作確認用のHTTPリクエスト集(IDEのHTTPクライアント用)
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
 → middleware.SetRequestContextWithTimeout   (ctxにタイムアウト。既定30秒)
 → Handler.Create                            (Bind → validator → usecase呼び出し。失敗は makeErrorResponse)
 → UseCase.CreateExercise                    (exercise.NewExercise でドメイン生成)
 → ExerciseRepository.Create                 (ULID採番 → INSERT → e.ID に反映)
 → toExerciseResponse → 201 JSON
```

## 4. コーディング規約・慣習(既存コードから読み取れるもの)

新規コードは既存に合わせる。

- **ドメインモデルに `json` タグを付けない方針**。コミット `ドメインモデルに直接json定義するのをやめて…` で request/response 構造体への変換方式に移行済み(`exercise_request.go` / `exercise_response.go`、変換関数 `toExerciseResponse`)。workout 集約は旧方式のままで、これから直す対象。
- ドメインのコンストラクタは `NewXxx(...) (*Xxx, error)`。不正値は `errors.go` のセンチネルエラーを返す。
- ID型は `type ID string`(パッケージ名と重複する `ExerciseID` は避ける)のように型を分ける。ID採番はインフラ層(リポジトリ)で行う。
- **名前の重複(stutter)を避ける**。`exercise.ExerciseID` ではなく `exercise.ID`、`workout.WorkoutSession` ではなく `workout.Session`(Linter が警告する)。
- リポジトリは `context.Context` を第一引数に取る。
- ハンドラは `rest.ResponseError{Message}` でエラーを返す。exercise はハンドラのメソッド `makeErrorResponse` が `errors.Is` でステータスを決める(NotFound → 404、不正値 → 400、それ以外 → 500 で固定文言 `system error.`、原因はログ)。
- エラーの判定は `==` ではなく **`errors.Is`**。包む(`fmt.Errorf("…: %w", err)`)ときは `%w`。
- ログは `log/slog`。`main` でロガーを1回作り、コンストラクタで注入する(`logger.With("component", …)`)。ログ属性の `err` は `slog.Any("err", err)`(文字列化しない)。
- 起動処理は `run(logger) error` に置き、`os.Exit` は `main` だけが呼ぶ(`defer` を確実に実行するため)。
- 環境変数の読み取りは `envReader` に集約し、エラーを溜めて最後に `errors.Join` で返す。検証ルールは読み取りの場所で行う。
- テストは**テーブル駆動 + `t.Run`**。`t.Setenv` で環境変数を設定し、「未設定」は `os.Unsetenv` を併用する。**失敗したら続きが無意味な検証は `require`、続けてよい検証は `assert`**。
- 日本語コミットメッセージ。コメントは日本語。
- ファイル名は `<集約>_<役割>.go`(`exercise_handler.go`, `exercise_usecase.go`)。

## 5. 開発手順

### 前提
Go 1.27+、Docker。

### ローカル実行(DBだけコンテナ)
```bash
cd backend
cp .env.example .env          # 値を編集。DATABASE_HOST=localhost(`.env` が無くても、環境変数が揃っていれば起動できる)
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

### 現状の検証結果(2026-12-03)
- `go build ./...` / `go vet ./...` / `gofmt` / `go test -race ./...` はいずれも成功。
- テストは exercise ドメインと `cmd/api`(設定の読み込み・検証)。カバレッジは `cmd/api` 63%、exercise ドメイン80%。handler・usecase・リポジトリは0件。
- DB結合の実動作(compose起動・APIの実リクエスト)は未検証。

## 6. 修正作業時の注意

- 実装はオーナーが行う(Go学習目的)。Claudeはレビュー・ヒント・設計相談を担当し、頼まれない限りコードを代わりに書かない。進め方は [tasks.md](./tasks.md)。
- 変更前に [improvements.md](./improvements.md) の該当項目を確認し、完了したら状態を更新する。
- 仕様が曖昧な機能(ワークアウトAPIの形、削除仕様など)は [requirements.md](./requirements.md) の「確認事項」をオーナーに確認してから実装する。
- 新しい集約を追加するときは、種目(exercise)の層構成(domain / usecase / rest の request・response / mysql repository)をそのまま踏襲する。
- コミット・pushはオーナーの指示があるまで行わない。

### ブランチ・PR の運用

- **`main` はルールセット(`protect-main`)で保護**されている。直接 push はできず、**PR 経由**で変更する(承認数は0。自分でマージできる)。
- 1つの作業 = 1ブランチ。ブランチ名は内容が分かるものにする(例: `feature/t1-fetch-slog-config`、`docs/update-progress`)。
- コミットは**変更の種類ごとに分ける**(機械的なリネームと挙動の変更を混ぜない)。メッセージは「1行目に要約、空行、本文」。日本語。
- マージは **merge または rebase**(squash だとコミットが1つにまとまる)。
- PR には Copilot のレビューが付く。**提案をそのまま適用したら、必ず手元で `go test` を回す**(CIが無く、赤いまま見過ごされやすい。PR #2 で実際に起きた)。
- 変更が正しく守られているかは、**コードを一時的に壊してテストが失敗するか**(ミューテーション)で確認すると確実。
