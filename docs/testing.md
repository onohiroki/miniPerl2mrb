# テスト方式

## 1. 基本方針

miniPerl の肯定テストは、**Perl 5 としても動くプログラム**にする。
system Perl をオラクルにして、stdout と終了コードを比較する。

```sh
perl -I testdata/stublib -I testdata/perlshim -MDataDumperLoad main.pl
```

miniPerl ができたら、同じ `main.pl` を miniPerl で実行して同じ結果を要求する。

```sh
miniperl -I testdata/stublib main.pl
```

## 2. テストランナー

`cmd/perlcompat` がテストを列挙して実行する。

```sh
go run ./cmd/perlcompat -update   # system Perl で stdout.txt / exit.txt を生成
go run ./cmd/perlcompat           # system Perl とゴールデンを比較
go run ./cmd/perlcompat -miniperl ./bin/miniperl
```

- テストディレクトリは `main.pl` を持つディレクトリ。
- `args.txt` があれば、1 行 1 引数として渡す。
- 終了コードは `exit.txt`（省略時 0）と比較する。
- 肯定テストは `stdout.txt` と完全一致。
- 負のテストは `error.txt` に期待する診断の部分文字列を書く。
  `-miniperl` 指定時だけ実行する。
- `go test ./...` はコーパスの形（main.pl、stdout.txt、error.txt、
  exit.txt、stderr.txt の整合）と、負のテストの判定ロジックを検査する。

## 3. ディレクトリ

```text
testdata/
├── stublib/           外部モジュールのテスト用スタブ
├── perlshim/          system Perl 側だけに足すシム
└── minip/
    ├── core/
    ├── control/
    ├── subs/
    ├── regex/
    ├── oo/
    ├── modules/
    ├── dumper/
    ├── json/
    ├── integration/
    └── negative/
```

各テスト:

```text
001_context/
├── main.pl
├── args.txt       # 任意
├── stdout.txt     # 肯定テスト
├── stderr.txt     # 任意（stderr も比較するテストだけ置く）
├── exit.txt       # 任意（非 0 のとき）
├── error.txt      # 負のテスト
└── lib/           # 任意（内部モジュール）
```

`stderr.txt` が存在する場合だけ stderr を比較する。`warn` の位置情報など
環境依存の出力を含むテストでは置かない。`-update` は `stderr.txt` が
存在するテストだけ stderr を更新する。

## 4. 外部モジュールのスタブ

`testdata/stublib/` に置く。system Perl には `-I`、miniPerl には
モジュール検索パスで渡す。

| スタブ | 内容 |
|---|---|
| `YAML.pm` | `YAML::Dump` / `YAML::Load` を Data::Dumper ベースで提供 |
| `Getopt/Long.pm` | `GetOptions` の使用サブセット。スカラーリファレンスに代入 |
| `File/Basename.pm` | `basename` / `dirname` |
| `Encode.pm` | `encode_utf8` / `decode_utf8` は no-op |

スタブは外部モジュールの実装ではない。テスト用の代替である。
`import` / `EXPORT` は使わず、完全修飾名で呼ぶ。

## 5. Data::Dumper のテストシム

system Perl には `Data::Dumper::Load` がない。
`testdata/perlshim/DataDumperLoad.pm` が、テスト時だけ `eval` で
`Load` / `LoadVars` を提供する。

```perl
package Data::Dumper;
use Data::Dumper ();
our ($VAR1, $LENS_DATA);
sub Load { ... eval ... }
sub LoadVars { ... eval ... }
1;
```

- system Perl は `-MDataDumperLoad` でこれを読む。
- miniPerl は組み込みの専用パーサを使う。
- テストソースは同じ。
- **miniPerl に `eval` は入れない**。シムはテスト専用。

## 6. ゴールデン

- `stdout.txt` は system Perl の出力。
- `exit.txt` は非 0 のときだけ。
- `make golden` で再生成。
- CI では Perl がなくても `stdout.txt` と比較できる。
- miniPerl の出力が違う場合は、まず仕様のどちらが正しいかを決める。
  Perl の出力を無条件に正としない（意図的な非互換がある）。

## 7. 正規化

テストは決定的にする。

- ハッシュ順に依存しない。`sort keys` を使う。
- オブジェクトアドレスを出さない。出す場合は `0x[0-9a-f]+` を置換する。
- 時刻・乱数・ファイルパスを使わない。
- `Data::Dumper` の生文字列を比較しない。ロード後の構造を比較する。
- `JSON` の pretty / 浮動小数はパース後の構造を比較する。

## 8. 負のテスト

未対応機能はコンパイルエラーになることを確認する。

- `main.pl` に未対応構文を書く。
- `error.txt` に期待する診断の部分文字列を書く。
- `-miniperl` 指定時に、非 0 終了と診断の包含を確認する。
- system Perl では有効な構文でもよい。miniPerl のプロファイルが違うことを
  記録する。

## 9. 品質ゲート

- `gofmt` / `go vet` / `go test` が通る。
- `go run ./cmd/perlcompat` が全肯定テストで通る。
- `-miniperl` 指定時に全テストが通る（コンパイラ実装後）。
- 不正入力でパニックしない。
- 新しい構文には、肯定テストか負のテストのどちらかを必ず付ける。
- 新しい仕様行には、対応するテストを付ける。

## 10. CI

- Go のビルドとテスト。
- system Perl でのゴールデン比較。
- miniPerl ができたら、go-mrbvm と C mruby の両方で実行。
- 負のテストの診断チェック。
- fuzz（パーサ）。

## 11. 仕様とテストの対応

| 仕様 | 主なテスト |
|---|---|
| §1 字句 | `core/001_literals`、`core/019_string_escapes`、`regex/*` |
| §2 文 | `control/*`、`oo/004_begin`、`modules/*`、`negative/*` |
| §3 式・演算子 | `core/003_truth`、`004_numeric_string`、`010_sprintf`、`013_list_ops`、`015_string_range`、`016_flipflop`、`029_assignment_ops` |
| §4 変数・コンテキスト | `core/002_context`、`006_hash`、`007_refs`、`008_autoviv`、`009_slices`、`011_scalar_refs`、`012_undef_defined`、`018_list_assignment`、`021_our` |
| §5 サブルーチン | `subs/*` |
| §6 パッケージ・OO | `oo/*`、`integration/003_perllens_core`、`integration/009_perllens_modules` |
| §7 モジュール | `modules/*`、`integration/009_perllens_modules` |
| §8 組み込み関数 | `core/005_array`、`006_hash`、`013_list_ops`、`022_string_funcs`、`026_sort_stability`、`027_math`、`028_say`、`regex/008_split` |
| §9 正規表現 | `regex/*` |
| §10 Data::Dumper | `dumper/*`、`integration/004_lens_dump`、`negative/027_dumper_code` |
| §11 JSON | `json/*`、`integration/005_json_lens`、`integration/006_seq_json_roundtrip` |
| §12 標準出力・CLI | `core/024_argv`、`core/025_stderr`、`core/030_argv_from_harness`、`control/008_exit`、`negative/017`〜`021`、`025`、`026` |
| §13 例外 | `control/007_eval_die`、`integration/007_error_handling` |
| §14 診断 | `negative/*` |
| §15 実行時・埋め込み | `docs/embedding.md`（コンパイラ実装後に統合） |
| §16 テスト契約 | この文書と `cmd/perlcompat` |
| §17 非目標 | `negative/*` |
