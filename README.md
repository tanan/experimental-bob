# experimental-bob

[stephenafamo/bob](https://github.com/stephenafamo/bob) を Go から使う際の検証プロジェクト。
SQL ファイルからモデルを生成し、`testcontainers` で起動した PostgreSQL 上でテストを通すことを目的とする。

## 構成

```
experimental-bob/
├── Makefile                # gen / test ターゲット
├── bobgen.yaml             # bobgen-sql 設定（pattern で 00_schema.sql のみを参照）
├── init/
│   ├── 00_schema.sql       # スキーマ DDL（モデル生成 & コンテナ初期化に使う）
│   └── 01_seed.sql         # シードデータ（コンテナ初期化のみ）
├── models/                 # bobgen-sql により生成（コミット対象）
├── dberrors/               # bobgen-sql により生成（コミット対象）
├── user.go                 # users テーブルに対する SUT 関数
├── post.go                 # posts テーブルに対する SUT 関数（users を JOIN）
├── helper_test.go          # testcontainers + bob.NewDB 共通セットアップ
├── user_test.go            # user.go のテスト
└── post_test.go            # post.go のテスト
```

## 技術スタック

| 用途 | ライブラリ |
| --- | --- |
| ORM / クエリビルダー | `github.com/stephenafamo/bob` |
| コード生成（DB 接続不要） | `github.com/stephenafamo/bob/gen/bobgen-sql` |
| PostgreSQL ドライバ | `github.com/jackc/pgx/v5/stdlib` |
| テスト用 DB | `github.com/testcontainers/testcontainers-go/modules/postgres` |
| アサーション | `github.com/google/go-cmp/cmp` |

## 使い方

### 1. モデル生成

`bobgen-sql` は実行中の DB を必要とせず、`init/00_schema.sql` を直接読んで `models/` を生成する。

```sh
make gen
```

スキーマ（`init/00_schema.sql`）を変更したら都度実行する。

### 2. テスト実行

`testcontainers` が `postgres:16-alpine` を起動し、`init/00_schema.sql` と `init/01_seed.sql` を初期化スクリプトとして適用する。

```sh
make test
```

> Docker デーモンが起動している必要がある。

## 検証している bob の機能

- **テーブル単位のクエリ**: `models.Users.Query(...).All(ctx, db)` / `.One(ctx, db)`
- **WHERE mod**: `models.SelectWhere.Users.Email.EQ("...")`
- **ORDER BY mod**: `sm.OrderBy(models.Posts.Columns.UpdatedAt).Desc()`
- **リレーションの Preload（JOIN 取得）**: `models.Preload.Post.User()` で `Post.R.User` を 1 クエリで populate

## SUT 関数

| 関数 | 説明 |
| --- | --- |
| `FindAllUsers(ctx, db)` | users 全件取得 |
| `FindUserByEmail(ctx, db, email)` | email で 1 件取得 |
| `FindAllPosts(ctx, db)` | posts 全件を `updated_at DESC` で取得（著者を Preload） |
| `FindPostsByUserID(ctx, db, userID)` | 指定ユーザーの posts を `updated_at DESC` で取得（著者を Preload） |
