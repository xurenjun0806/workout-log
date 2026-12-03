# 要件整理(workout-log)

> **このドキュメントの位置づけ**
> 仕様書が存在しなかったため、コード・SQL・コミット履歴から**意図を推測して**整理したもの。
> 各項目には確度を付けている。修正作業の前提にしてよいが、「推測」「要確認」の項目はオーナー(ニンクン)に確認すること。
>
> - ✅ 実装済み(コードで確認できる)
> - 🚧 一部実装/スタブ(コードはあるが動作しない)
> - ⬜ 未実装(型や宣言のみ、またはコメントアウト)
> - ❓ 推測・要確認

調査時点: 2026-11-12 / 最終コミット `dbd9b4b`
**進捗の最終更新: 2026-12-03 / `main` `28667ac`**(PR #2 までを反映。DBを使った実動作は未検証)

---

## 1. プロダクトの目的

筋トレ(ジム等)の**トレーニング記録アプリ**。
「いつ・どの種目を・何セット・何回・何kgでやったか」を記録し、後から振り返れるようにする。

現状は **Go製のバックエンドAPIのみ**(フロントエンドなし)。ルートREADMEは「モノレポ」とだけ書かれており、将来フロントを同居させる想定(❓)。

## 2. 用語

| 用語 | 意味 | コード上の名前 |
|---|---|---|
| 種目 (Exercise) | スクワット等のマスタ。ユーザーが登録する | `exercise.Exercise` |
| ワークアウト (Workout Session) | 1回のトレーニング(開始〜終了) | `workout.WorkoutSession` |
| ワークアウト項目 (Item) | セッション内で行った1種目分 | `workout.WorkoutItem` |
| セット (Set) | 1セット分の回数と重量 | `workout.Set` |
| タグ (Tag) | セッションに付ける分類ラベル(「胸の日」等 ❓) | `workout.Tag` |

## 3. ドメインモデル

```
Exercise (集約ルート)               WorkoutSession (集約ルート)
├ ID          ULID(26文字)          ├ ID         (未採番ロジックなし)
├ Name        必須・一意 ✅         ├ StartedAt  必須
├ BodyPart    部位(自由文字列)      ├ EndedAt    任意(*time.Time)
├ Description 任意                   ├ Notes      メモ
├ CreatedAt                          ├ Tags       []Tag
└ UpdatedAt                          └ Items      []WorkoutItem
                                           ├ ID
                                           ├ ExerciseID  → Exercise を参照(ID参照)
                                           ├ Position    セッション内の順序
                                           └ Sets []Set
                                                 ├ SetNumber  1始まり
                                                 ├ Reps       1以上
                                                 └ WeightKg   0以上可(自重種目のため)
```

### ドメインルール(コードから読み取れるもの)

| ルール | 場所 | 状態 |
|---|---|---|
| 種目名は空不可 | `exercise.NewExercise` | ✅ |
| 種目名は一意 | DB `UNIQUE` 制約 | ✅(エラー変換は未実装 → 改善 I-06) |
| 種目の `BodyPart` はAPI層で必須 | `CreateExerciseRequest` の validate タグ | ✅(ドメイン層では未検証) |
| セットの `SetNumber > 0`、`Reps > 0` | `workout.Set.IsValid` | ✅ |
| `WeightKg` は 0 を許容(自重) | `workout.Set.IsValid` コメント | ✅ |
| 項目には `ExerciseID` が必須 | `WorkoutItem.IsValid` | ✅ |
| 項目追加時に項目自身の妥当性を検証 | `WorkoutSession.AddItem` | ✅ |
| セッションの `StartedAt` 必須 | validate タグのみ(未実行) | 🚧 |
| `EndedAt >= StartedAt` | なし | ⬜ ❓ 入れるべきか要確認 |
| 体重単位は kg 固定 | フィールド名 `WeightKg` | ✅ ❓ lb 対応は不要? |

## 4. 機能一覧

### 4.1 種目マスタ管理

| 機能 | 状態 | 備考 |
|---|---|---|
| 種目の登録 | ✅ | `POST /exercises` |
| 種目の単体取得 | ✅ | `GET /exercises/:id`。存在しないIDは404 |
| 種目の一覧取得 | ✅ | `GET /exercises?limit=`。`created_at` の降順。`limit` は省略時50、1〜500(範囲外・数値以外は400)。ページネーション(カーソル等)は未決定 ❓ |
| 種目の削除 | 🚧 | リポジトリの `Delete` が何もせず nil を返すスタブ(204が返るが削除されない) |
| 種目の検索 | ⬜ | `Search` がコメントアウトされている。検索条件は未定義(部位・名前部分一致? ❓) |
| 種目の更新 | ⬜ | 未着手 ❓ |

### 4.2 ワークアウト記録

| 機能 | 状態 | 備考 |
|---|---|---|
| ドメインモデル(セッション/項目/セット) | ✅ | `domain/aggregates/workout` |
| 記録の保存 | ⬜ | ハンドラ(`POST /workout`)のみ存在。**ルート未登録・usecase/リポジトリ/テーブルなし** |
| 記録の単体取得 | ⬜ | 同上 |
| 記録の削除 | ⬜ | 同上 |
| 記録の一覧取得 | ⬜ | ハンドラはコメントアウト。usecase IF は `([]WorkoutSession, string, error)` で、**カーソルページネーション**を想定している(❓) |
| 記録の更新 | ⬜ | `Save` が新規/更新兼用の想定か不明 ❓ |

### 4.3 将来機能の候補(❓ コードに根拠はないが、記録アプリとして自然なもの)

いずれも要確認。**実装前にオーナーへ確認すること**。

- 種目ごとの履歴・自己ベスト(PR)・ボリューム推移
- 期間・タグ・部位での記録絞り込み
- ユーザー管理・認証(現状ユーザー概念がなく、全データが共有される単一ユーザー前提 ❓)
- セットの拡張項目(RPE、休憩時間、ウォームアップ区別、メモ)

## 5. API仕様(現状)

ベースURL: `http://localhost:9090`(`SERVER_ADDRESS` で変更可)。認証なし。
エラー形式: `{"message": "<string>"}`

### 5.1 種目

| メソッド | パス | リクエスト | 成功 | 備考 |
|---|---|---|---|---|
| POST | `/exercises` | `{"name": string(必須), "body_part": string(必須), "description": string}` | 201 + Exercise | 検証エラー400。**名前の重複は500**(本来409 → I-06)。500のレスポンスは `system error.` 固定 |
| GET | `/exercises` | クエリ `limit`(任意) | 200 + `[]Exercise` | `created_at` の降順。`limit` は省略時50、1〜500。範囲外・数値以外は400(`invalid limit`) |
| GET | `/exercises/:id` | なし | 200 + Exercise | 存在しない場合は404 |
| DELETE | `/exercises` | `{"id": string}` ボディ | 204 | **削除されない**(スタブ)。パス設計も非標準(→ I-02) |

Exercise レスポンス:
```json
{
  "id": "01J...(ULID)",
  "name": "Squat",
  "body_part": "Legs",
  "description": "Compound lift",
  "created_at": "2025-10-01T12:00:00Z",
  "updated_at": "2025-10-01T12:00:00Z"
}
```

### 5.2 ワークアウト(ハンドラのみ・未登録)

`workout_handler.go` に以下の定義があるが、`main.go` で `NewWorkoutHandler` が呼ばれておらず**到達不能**。
パスが単数形 `/workout` で、種目の `/exercises`(複数形)と不揃い。

| メソッド | パス | 備考 |
|---|---|---|
| POST | `/workout` | ドメインモデルをそのままbind/返却(request/response変換なし) |
| GET | `/workout/:id` | |
| DELETE | `/workout/:id` | |

## 6. データ永続化

- DB: **MySQL 8.4**(docker-compose)
- ID: アプリ側で ULID を採番(`CHAR(26)`)。**採番は ExerciseRepository.Create 内**
- 時刻: `DATETIME(6)`。接続DSNは `parseTime=1`(`loc` 未指定 = UTC)

現行スキーマ(`backend/workout-log.sql`)は **exercise テーブルのみ**。

```sql
exercise(
  id          CHAR(26) PK,
  name        VARCHAR(255) NOT NULL UNIQUE,
  body_part   VARCHAR(255) NOT NULL,
  description VARCHAR(255) NOT NULL,
  created_at  DATETIME(6) DEFAULT CURRENT_TIMESTAMP(6),
  updated_at  DATETIME(6) DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6)
)
```

ワークアウト用テーブルは未設計。ドメインモデルから起こすと概ね次の4テーブルになる(案 ❓):
`workout_session` / `workout_item`(session_id, exercise_id FK, position) / `workout_set`(item_id FK, set_number, reps, weight_kg) / `workout_session_tag`(session_id, tag)。

## 7. 設定(環境変数)

`backend/.env` があれば `godotenv` で読む(**無くても起動は続ける**。警告ログのみ)。環境変数は起動時に検証し、**不備はまとめてエラーにして終了する**。雛形は `backend/.env.example`。
実装は `cmd/api/config.go`(キー名・既定値)と `cmd/api/env.go`(読み取りと検証ルール)。必須の文字列は**空文字も未設定扱い**。

| 変数 | 用途 | 既定値 | 検証 | `.env.example` に記載 |
|---|---|---|---|---|
| `DATABASE_HOST` | DBホスト | なし(必須) | 空不可 | ✅ (`localhost`) |
| `DATABASE_PORT` | DBポート | なし(必須) | 整数、1〜65535 | ✅ |
| `DATABASE_NAME` | DB名 | なし(必須) | 空不可 | ✅ |
| `DATABASE_USER` | DBユーザー | なし(必須) | 空不可 | ✅ |
| `DATABASE_PASS` | DBパスワード | なし(必須) | 空不可 | ✅ |
| `MYSQL_ROOT_PASSWORD` | MySQLコンテナのroot PW(compose用) | なし | アプリは読まない | ✅ |
| `CONTEXT_TIMEOUT` | リクエストタイムアウト(秒) | 30 | 整数、1以上(空・数値以外はエラー) | ❌ |
| `SERVER_ADDRESS` | 待受アドレス | `:9090` | 空不可(**形式は未検証** → I-35。`:9999` の形で指定する) | ❌ |

## 8. 非機能要件

現状、明示された非機能要件はない。以下は現状の実態と、あるべき姿の案(❓)。

| 項目 | 現状 | 案 |
|---|---|---|
| 認証・認可 | なし | 要確認(個人利用ならなしでも可。公開するなら必須) |
| CORS | 未設定 | フロント追加時に必要 |
| ロギング | `log/slog`(TextHandler、標準出力、`AddSource`)。`main` で1回作り、Repository・Handler に `With("component", …)` で注入。リクエストログは未設定 | リクエストログ、出力先の切り替え(T3.4) |
| 障害対応 | recover middleware なし | `middleware.Recover()` 追加 |
| タイムアウト | リクエストごとに context timeout(既定30秒) | 現状維持で可 |
| テスト | ドメイン(exercise)と `cmd/api`(設定の読み込み・検証)。handler・usecase・リポジトリは0件 | usecase/handler/repository(DB結合)テスト |
| CI | なし(`main` はルールセットで保護。PR 経由でのみ変更可) | `make verify test` を回すGitHub Actions |

## 9. オーナーへの確認事項(未決定事項)

実装を進める前に決めたいこと。

1. **ユーザー概念**: 単一ユーザー(自分専用)か、マルチユーザーか?(認証・全テーブルの `user_id` に影響)
2. **フロントエンド**: 作る予定か? 作るならどの技術か(モノレポ構成に影響)
3. **種目の `BodyPart`**: 自由文字列のままか、定義済み一覧(胸/背中/脚…)にするか
4. **種目の削除仕様**: ワークアウトで使用中の種目を消せるか(禁止 / 論理削除 / カスケード)
5. **ワークアウト保存**: 新規作成のみか、更新(PUT)も必要か。進行中セッションに途中でセットを追加する使い方か、終了後にまとめて入力する使い方か
6. **一覧のページネーション**: カーソル方式(usecase IFの形)でよいか
7. **タグ**: 自由入力か、マスタ管理か
8. **重量単位**: kg固定でよいか

## 10. 参照

- アーキテクチャと開発手順: [architecture.md](./architecture.md)
- 既知の問題と改善項目: [improvements.md](./improvements.md)
