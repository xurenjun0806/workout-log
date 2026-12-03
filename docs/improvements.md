# 改善が必要な点

> 調査時点: 2026-11-12 / コミット `dbd9b4b`
> **進捗の最終更新: 2026-12-03 / `main` `28667ac`(PR #2 マージ時点)**。完了・一部完了の項目には、行末に `【…】` で内容を書いてある。
> コードを全ファイル読んだ上で洗い出したもの。`go build` / `go vet` / `go test` は通る。DBを使った実動作は未検証のため、「実行して確認」ではなく**コード読みによる指摘**である点に注意。
>
> 優先度: **P0** = 動かない/嘘をつく(バグ) / **P1** = 品質・設計・安全性 / **P2** = 整備・あると良い
> 状態: ⬜ 未着手 / 🔧 作業中 / ✅ 完了(完了時はここを更新する)

## サマリ

プロジェクトは「種目マスタ」の途中まで実装された段階。**種目API4本のうち、作成・単体取得・一覧取得の3本が動く**(PR #2 で一覧取得と404を実装。DBを使った実動作は未検証)。削除はまだスタブ。ワークアウト記録(本来の主機能)はドメインモデルがあるだけで、APIとして到達できない。

起動処理(`run()` 化、`log/slog`、環境変数の構造化と検証)は整い、`cmd/api` の設定まわりにはテストがある。一方、handler・usecase・リポジトリのテストは未作成。

| 優先度 | 件数 | ✅ 完了 | 🔧 一部完了 |
|---|---|---|---|
| P0 | 6 | 2(I-01, I-03) | 0 |
| P1 | 19 | 3(I-07, I-08, I-10) | 4(I-11, I-14, I-21, I-25) |
| P2 | 12 | 0 | 3(I-27, I-31, I-34) |

---

## P0: バグ・未完成(動作が仕様と食い違う)

| ID | 状態 | 問題 | 場所 | 対応案 |
|---|---|---|---|---|
| I-01 | ✅ | `GET /exercises` が**常に空配列**を返す。リポジトリ `Fetch` が `return make([]exercise.Exercise, 0), nil` のスタブ | `exercise_repository.go` `Fetch` | `SELECT ... ORDER BY ... LIMIT ?` を実装(既存の `fetch` ヘルパーを使える)。ページネーション方針は要確認 <br>**【✅ PR #2 で完了】`ORDER BY created_at DESC LIMIT ?`。`limit` はクエリパラメータ(省略時50、1〜500、範囲外・数値以外は400)。同値時の順序は未対応(I-37)** |
| I-02 | ⬜ | `DELETE /exercises` が**何も削除せず 204 を返す**(リポジトリ `Delete` が `return nil`)。さらにボディでIDを渡す非標準設計で、`deleteRequest` の `validate:"required"` も実行されない | `exercise_repository.go` `Delete` / `exercise_handler.go` | `DELETE /exercises/:id` に変更し、実削除を実装。存在しないIDは404。使用中種目の扱いは要確認 |
| I-03 | ✅ | 存在しない種目の `GET /exercises/:id` が **500** になる。`exercise.ErrNotFound` が `getStatusCode` で未処理 | `exercise_handler.go` `getStatusCode` | `ErrNotFound` → 404 <br>**【✅ PR #2 で完了】`makeErrorResponse` が `ErrNotFound` → 404。**テストは未作成**(T2.2)** |
| I-04 | ⬜ | **ワークアウト記録が使えない**。`NewWorkoutHandler` が `main.go` で呼ばれず、WorkoutUseCase の実装もリポジトリもテーブルも存在しない。アプリの主目的が未実装 | `main.go` / `interfaces/rest/workout` / `usecase`(なし) / `workout-log.sql` | usecase・リポジトリ・テーブル・request/response を種目と同じ構成で追加(→ I-26)。**先に要確認事項(requirements.md §9)を確認** |
| I-05 | ⬜ | **`docker compose up` がそのままでは動かない**: ① `./config.json` をマウントしているが存在しない(Dockerは同名ディレクトリを作ってしまう) ② `.env.example` の `DATABASE_HOST=localhost` はコンテナ内のwebからは mysql に届かない(compose上のホスト名は `mysql-db`) ③ `.env` をコンテナ内にマウントして `godotenv` に読ませる構造 | `docker-compose.yml` / `.env.example` / `main.go` | `config.json` マウント削除。web用の `DATABASE_HOST` は compose の `environment` で `mysql` に上書き。`.env` マウントは不要に(I-10で解消) <br>**【メモ】③の `.env` 依存は I-10 の対応で不要になったが、compose 側のマウント(`./.env` / `./config.json`)は未整理** |
| I-06 | ⬜ | 種目名の**重複登録が 500** になる(DBのUNIQUE違反=MySQLエラー1062がそのまま返る)。`repositories.ErrExistsExercise` は「IDが既にある」場合にしか使われておらず、名前重複の用途ではない | `exercise_repository.go` `Create` / `getStatusCode` | 1062 を検出してドメイン/リポジトリ層のエラー(例 `ErrDuplicateName`)に変換し 409 を返す <br>**【メモ】`Create` は `ExecContext` に変更済み(PR #2)。重複名のエラー変換(409)は未対応(T1.3 の続き)** |

---

## P1: 品質・設計・安全性

### バックエンド実装

| ID | 状態 | 問題 | 場所 | 対応案 |
|---|---|---|---|---|
| I-07 | ✅ | `PrepareContext` した `stmt` を**Closeしていない**(リクエストごとにリーク)。そもそも1回きりの実行なら Prepare 不要 | `exercise_repository.go` `Create` | `Conn.ExecContext` を直接使う <br>**【✅ PR #2 で完了】`PrepareContext` をやめ、`ExecContext` を直接呼ぶ形に変更** |
| I-08 | ✅ | `fetch` で `rows.Err()` を確認していない。`rows.Close()` のエラー処理が空の `if` | `exercise_repository.go` `fetch` | ループ後に `rows.Err()` を確認。空ifは削除 <br>**【✅ PR #2 で完了】`rows.Err()` を確認。`rows.Close()` のエラーはログ出力に変更** |
| I-09 | ⬜ | `validator.New()` を**リクエストごとに生成**している(リフレクションのキャッシュが毎回破棄され高コスト)。さらにエラーメッセージに内部の構造体名が出る(`Key: 'CreateExerciseRequest.Name' ...`) | `interfaces/rest/helper.go` | パッケージ変数で1回だけ生成、または Echo の `e.Validator` に登録。メッセージを利用者向けに整形 |
| I-10 | ✅ | `init()` で `godotenv.Load()` し、**`.env` が無いと即 `log.Fatal`**。本番/CIで環境変数を直接渡す運用ができない | `main.go` | `.env` が無くても続行(あれば読む)。設定読み込みを専用関数/構造体にまとめ、必須項目を起動時に検証 <br>**【✅ PR #2 で完了】`.env` が無くても続行(警告ログ)。`config.go` / `env.go` で必須項目・範囲を起動時に検証し、不備はまとめて報告。テストあり。**残り**: `SERVER_ADDRESS` の形式検証(I-35)** |
| I-11 | 🔧 | **`defer dbConn.Close()` が実行されない**(最後の `log.Fatal(e.Start())` は `os.Exit` するため)。また deferred 内の `log.Fatal` も不適切。グレースフルシャットダウンなし | `main.go` | `signal.NotifyContext` + `e.Shutdown(ctx)` を実装し、`main` が正常にreturnする構造に <br>**【🔧 PR #2 で一部完了】`run() error` 化で `defer` が実行されるようになった。**グレースフルシャットダウンは未実装**(T3.3)** |
| I-12 | ⬜ | DSNを文字列連結で組み立てている。パスワードに `@` `/` 等が含まれると壊れる。`loc` 未指定(UTC固定)で、アプリ側の `time.Now()`(ローカル)との関係が暗黙 | `main.go` | `mysql.Config` + `FormatDSN()` を使う。`ParseTime: true`、`Loc` を明示(UTC統一が無難) |
| I-13 | ⬜ | コネクションプール設定(`SetMaxOpenConns` 等)なし | `main.go` | 設定値を追加 |
| I-14 | 🔧 | **内部エラー文言をそのままクライアントへ返却**している(500でも `err.Error()`。DBエラー詳細が漏れる)。`getStatusCode` が `switch err` の直接比較で、`fmt.Errorf("%w")` でラップすると判定が外れる | `exercise_handler.go` / `workout_handler.go` | `errors.Is` で判定。500は汎用メッセージを返し、詳細はログへ <br>**【🔧 PR #2 で一部完了】exercise 側は `errors.Is` 判定、500は固定文言 `system error.`(原因はログ出力)。**workout 側(`workout_handler.go`)は未配線のまま `err.Error()` を返している**ので、配線時(T4.5)に直す** |
| I-15 | ⬜ | Echo の `Recover` / リクエストログ / BodyLimit / CORS が未設定 | `main.go` | `middleware.Recover()`、`RequestLogger`、`BodyLimit` を追加。CORS はフロント導入時 |
| I-16 | ⬜ | `GetByID` 等で**IDの形式検証がない**(`ErrInvalidExerciseID` が定義だけで未使用)。パスパラメータの `:id` を素通しでDBへ | `exercise_handler.go` / usecase | ULID形式(26文字)をパースして検証し、不正なら400 |

### ドメイン・設計

| ID | 状態 | 問題 | 場所 | 対応案 |
|---|---|---|---|---|
| I-17 | ⬜ | ドメイン検証が薄い。`NewExercise` は名前の空チェックのみ(空白のみ・255文字超・`BodyPart` 空を通す)。API層では `BodyPart` 必須なのにドメインでは不問で、**ルールが層に分散**している | `exercise.go` | 不変条件はドメインに集約(trim、長さ、BodyPart必須)。API層のvalidateは形式チェックに限定 |
| I-18 | ⬜ | workout 集約が方針に反して**ドメインに `json`/`validate` タグ**を持ち、ハンドラがドメインを直接 Bind/返却している(過去コミットで exercise は分離済み) | `workout/*.go` / `workout_handler.go` | request/response 構造体を作り、タグはそちらへ移す <br>**【メモ】PR #2 のレビュー(Copilot)でも指摘あり。ワークアウト機能の実装時(T4.2)に対応する方針** |
| I-19 | ⬜ | `NewWorkoutSession` が**一切検証せず常に nil エラー**。`EndedAt < StartedAt`、`Items` の `Position` 重複、`Tag` の空文字などを許す。`WorkoutSessionID` に `HasId` がない。`validate:"required"` を付けた `Position` は 0 起点を拒否してしまう(が、そもそも検証は実行されない) | `workout/session.go` / `item.go` | 不変条件を定義(位置の連続性、時刻の前後関係等)してコンストラクタとメソッドで保証 |
| I-20 | ⬜ | `WorkoutItem.AddSet` / `WorkoutSession.AddItem` が `(自身, error)` を返す不自然なシグネチャ。値渡し(`Set`/`WorkoutItem`)で `Sets` スライスが共有される恐れ。`SetNumber` を呼び出し側が指定する設計で、重複や欠番を防げない | `workout/item.go` / `session.go` | error のみ返す。`SetNumber` は集約側で自動採番 |
| I-21 | 🔧 | `README` の記述が実態と異なる(「リポジトリのインターフェースもdomainに定義」→ 実際は usecase)。`main.go` に古い `// TODO: useCaseはいったんダミーで` が残存 | `backend/README.md` / `main.go` | どちらかに統一して更新。TODOコメント削除 <br>**【🔧 PR #2 で一部完了】古い `TODO` コメントは削除済み。`backend/README.md` の記述(リポジトリIFの置き場所)は未更新** |

### DB・インフラ

| ID | 状態 | 問題 | 場所 | 対応案 |
|---|---|---|---|---|
| I-22 | ⬜ | `created_at`/`updated_at` が **NULL許容**(`DEFAULT` のみで `NOT NULL` なし)。NULLが入るとスキャン(`time.Time`)が失敗する。文字セット/照合順序の指定なし。マイグレーション管理なし(初期SQLのみ) | `workout-log.sql` | `NOT NULL` 追加、`utf8mb4` 明示。マイグレーションツール導入(golang-migrate 等)を検討 |
| I-23 | ⬜ | `Makefile` の `run`/`build` が毎回 `fmt vet tidy` を実行し、**`go.mod`/ソースを書き換える**。Dockerfileの `make build` も同様で、ビルドが非再現的(ビルド中に `go mod tidy` がネットワークアクセス) | `Makefile` / `Dockerfile` | `verify` と `run`/`build` を分離。Dockerfile は `go build` を直接実行 |
| I-24 | ⬜ | docker-compose: `command: mysqld --user=root`(不要で非推奨)、web に `MYSQL_ROOT_PASSWORD` を含む `.env` 全体を渡している、3306を全IFに公開 | `docker-compose.yml` | 不要な `command` を削除。`env_file` ではなく必要な変数のみ。公開は `127.0.0.1:3306:3306` に |
| I-25 | 🔧 | Dockerfile: `COPY . .` の後に依存取得するためレイヤーキャッシュが効かない、rootで実行、`alpine:latest` で非固定、`apk upgrade` の多用 | `Dockerfile` | `go.mod`/`go.sum` を先にCOPYして `go mod download`。非root実行。ベースイメージを固定 <br>**【🔧 一部完了】ベースイメージを `golang:1.27.4-alpine3.24` / `alpine:3.24` に固定(PR #1・#2)。レイヤーキャッシュ・非root実行は未対応** |

---

## P2: 整備・拡張

| ID | 状態 | 問題 | 対応案 |
|---|---|---|---|
| I-26 | ⬜ | **ワークアウト永続化の設計がない**(テーブル、リポジトリ、トランザクション境界)。集約(session + items + sets + tags)を1トランザクションで保存する必要がある | requirements.md §6 の4テーブル案をベースに設計。保存は `sql.Tx` で |
| I-27 | 🔧 | **テストがほぼない**。ドメイン2件のみ(しかも `assert.NotNil` が重複)。usecase・handler・リポジトリは0件。workout ドメインも0件 | usecase(モックRepository)、handler(`httptest`)、リポジトリ(docker上のMySQL結合)の順で追加。`Set.IsValid` などはテーブル駆動で <br>**【🔧 PR #2 で一部完了】`cmd/api`(環境変数の読み込み・検証ルール)にテストを追加し、ミューテーションでも確認済み。**handler・usecase・リポジトリ・workout は0件**(T2.1・T2.2)** |
| I-28 | ⬜ | CIなし、lint設定なし | GitHub Actions で `make verify test`、`golangci-lint` 導入 <br>**【メモ】PR #2 では、CIが無いため、テストが失敗しているコミットが一時 push された(自動修正の適用後に `go test` を回し忘れた)。CIがあれば防げた** |
| I-29 | ⬜ | API仕様書(OpenAPI)なし | `docs/` に OpenAPI を置くか、本docsのAPI表を正とする |
| I-30 | ⬜ | ルート `README.md` が `# モノレポ` の1行のみ。ライセンス未記載 | プロジェクト概要・起動手順を記載 |
| I-31 | 🔧 | `.gitignore` に `_*`(アンダースコア始まりを全無視)があり意図不明で危険。`config.json` 等は未考慮。ルートに `.gitignore` なし | `_*` を削除し、必要なものだけ列挙 <br>**【🔧 一部完了】ルートに `.gitignore`(`.DS_Store`, `.idea/`)を追加。`backend/.gitignore` の `_*` は未対応** |
| I-32 | ⬜ | Makefile の `.PHONY` に存在しないターゲット(`help`/`deps`/`generate`)を宣言し、`verify` が `.PHONY` に未登録。各ターゲットの `##` コメントを使う `help` が無い | 整理して `help` を実装 |
| I-33 | ⬜ | `.env.example` に `CONTEXT_TIMEOUT` / `SERVER_ADDRESS` がない(コードは参照している) | 追記 <br>**【メモ】`CONTEXT_TIMEOUT` / `SERVER_ADDRESS` は任意項目(未設定なら既定値)。`.env.example` への追記は未対応** |
| I-34 | 🔧 | 細かい整理: `db/db.go` が空ファイル / `ErrInvalidExerciseID` 未使用 / `ExerciseID.HasId` のレシーバ名が `wi`(コピペ由来)/ ハンドラ内で変数名 `exercise` がパッケージ名を隠蔽 / `log.Fatal("...", err)` のメッセージ末尾スペース欠落 / 一覧のlimitがハンドラ固定値 100 | 見つけ次第整理 <br>**【🔧 PR #2 で一部完了】`log.Fatal` の文言、limit の固定値100、変数名 `exercise` のシャドーイングは解消。**残り**: `db/db.go` が空ファイル / `ErrInvalidExerciseID` が返されない(判定のみ) / `ID.HasId` のレシーバ名 `wi`** |
| I-35 | ⬜ | `SERVER_ADDRESS` の**形式検証がない**。`9999`(コロンなし)は `loadEnvConfig` を通り、`e.Start` で `missing port in address` となって起動時に初めて失敗する(PR #2 のレビューで指摘。テストデータだけ修正済み)。場所: `config.go` | `net.SplitHostPort` などで形式を検証し、他の設定エラーとまとめて報告 |
| I-36 | ⬜ | `ErrLimit`(`invalid limit`)が**ドメイン層**にある。クエリの検証エラーで、種目の不変条件ではないため、層の役割とずれる。ハンドラが `makeErrorResponse` を通さず直接400を組み立てている。場所: `domain/aggregates/exercise/errors.go` / `exercise_handler.go` | ハンドラ層に置く、またはドメインのエラーを使わない形にする(方針は要決定) |
| I-37 | ⬜ | 一覧の `ORDER BY created_at DESC` が、`created_at` が同値のとき**順序不定**。ULID は作成順に並ぶ性質があるので `id` を併用すると安定する。場所: `exercise_repository.go` `Fetch` | `ORDER BY created_at DESC, id DESC` |

---

## 推奨する着手順

> 学習用の具体的なタスク分割は [tasks.md](./tasks.md) を参照。以下はその大枠。

1. **P0 の I-01〜I-03, I-06**(種目APIを「ちゃんと動く」状態にする。小さく独立していて安全)
   → I-01・I-03 は完了。**残りは I-06(重複名 → 409)と I-02(削除)**
2. **I-05**(composeで一発起動できる状態にし、以降の動作確認を楽にする)
3. **I-27 の一部**(種目API周りにテストを足して、以降のリファクタの安全網にする)
   → 設定まわりは完了。**次は `makeErrorResponse` と `Fetch` ハンドラ(T2.2)**
4. **P1 の実装系**(I-07〜I-16)をまとめて
5. **要確認事項の回答を受けて I-04 / I-26(ワークアウト機能)**
6. P2 の整備

> I-04 は主機能なので最も重要だが、仕様の確認事項が多く工数も大きい。1〜3 で土台を固めてから着手するのを推奨。
