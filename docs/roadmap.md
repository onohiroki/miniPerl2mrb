# ロードマップ

## マイルストーン

| 段階 | 内容 | 状態 |
|---|---|---|
| **S0** | 仕様、プロファイル、アーキテクチャ、テスト方針、差分テストランナー、最初のテスト | 完了 |
| **S1** | 字句・式・スカラー・配列・ハッシュ・コンテキスト | 未着手 |
| **S2** | リファレンス・autovivification・スライス | 未着手 |
| **S3** | 制御構文・文修飾子・do/eval | 未着手 |
| **S4** | サブ・`@_`・クロージャ・`wantarray` | 未着手 |
| **S5** | 正規表現 | 未着手 |
| **S6** | 最小 OO・`BEGIN` | 未着手 |
| **S7** | 内部モジュール | 未着手 |
| **S8** | Data::Dumper（Dumper + Load/LoadVars） | 未着手 |
| **S9** | JSON（JSON/JSON::PP） | 未着手 |
| **S10** | seq2yaml / yaml2seq / perllens core の統合 | 未着手 |

## S0 — 仕様とテスト

- `docs/spec-v0.1.md`
- `docs/profile.md`
- `docs/architecture.md`
- `docs/testing.md`
- `docs/embedding.md`
- ADR 0001–0005
- `cmd/perlcompat`
- `testdata/stublib`
- `testdata/perlshim`
- `testdata/minip` の肯定・負のテスト
- system Perl でのゴールデン生成

完了条件:

- `go run ./cmd/perlcompat` が全肯定テストで通る。
- 負のテストが一覧できる。
- 仕様の各節に対応するテストがある。

## S1 — コア

- レキサー: sigil、数値、文字列、q/qq/qw、heredoc、正規表現
- パーサ: 式、代入、if/unless/while/until、文修飾子、ブロック
- セルモデル、コンテキスト、真偽値、数値/文字列
- 配列、ハッシュ、リスト演算子
- `print` / `printf` / `sprintf`

完了条件:

- `core/*` のテストが system Perl と一致。
- コンパイルエラーに位置情報が付く。

## S2 — リファレンス

- `\`、`[]`、`{}`、`$$`/`@$`/`%$`、`->`
- autovivification
- 配列スライス、`$#`
- `foreach` / `map` / `grep` のセル束縛

完了条件:

- `core/007`〜`009` が一致。
- エイリアスの専用テストが通る。

## S3 — 制御

- `if` / `elsif` / `else` / `unless`
- `while` / `until` / C 形式 `for` / `foreach`
- `last` / `next` / `redo` / ラベル
- `do { }` / `do { } while`
- `eval { }` / `die` / `$@`

完了条件:

- `control/*` が一致。
- `die` の位置情報が正しい。

## S4 — サブ

- `sub` / `@_` / `return` / 再帰
- 無名サブ / クロージャ / コードリファレンス
- `wantarray`
- ファイルスコープ `my`

完了条件:

- `subs/*` が一致。
- 引数エイリアスのテストが通る。

## S5 — 正規表現

- `m//` / `s///` / `tr///` / `qr//`
- キャプチャ変数
- `/i` `/m` `/s` `/x` `/g`
- パターン変換
- 両 VM での一致

完了条件:

- `regex/*` が一致。
- mruby-regexp と regexp2 の共通サブセットで通る。

## S6 — OO

- `bless` / `->method` / `@ISA` / `ref` / `__PACKAGE__`
- `BEGIN`
- クラスメソッド
- 完全修飾サブ呼び出し

完了条件:

- `oo/*` が一致。
- perllens のコアクラスがコンパイルできる。

## S7 — モジュール

- `use` / `require` / `use lib`
- パッケージのフラット化
- `@ISA` をまたぐ継承
- テストスタブ

完了条件:

- `modules/*` が一致。
- perllens の `use Lens::...` が通る。

## S8 — Data::Dumper

- `Dumper`
- `Load` / `LoadVars` の専用パーサ
- 共有リファレンス、自己参照、循環
- スカラーリファレンス
- blessed オブジェクト

完了条件:

- `dumper/*` が一致。
- system Perl の Data::Dumper 出力を読める。
- `eval` を使っていない。

## S9 — JSON

- `JSON` / `JSON::PP`
- encode/decode
- `canonical` / `pretty`
- `JSON::PP::true` / `false`
- `allow_blessed` / `convert_blessed` / `TO_JSON`

完了条件:

- `json/*` が一致。
- `JSON::PP` をオラクルにした差分が通る。

## S10 — 統合

- `seq2yaml` の解析部分
- `yaml2seq` の組み立て部分
- perllens の `Lens` / `Glass` / `Surface` / `Ray` / `Wavelength`
- JSON と Data::Dumper のデータ経路

完了条件:

- `integration/*` が一致。
- ファイル I/O なしでコアが動く。

## 品質ゲート

1. `gofmt -l .` が空。
2. `go vet ./...` が通る。
3. `go test ./...` が通る。
4. `go run ./cmd/perlcompat` が通る。
5. `-miniperl` 指定時に全テストが通る。
6. 不正入力でパニックしない。
7. 新しい構文に肯定/負のテストがある。
8. 仕様の各行に対応するテストがある。
