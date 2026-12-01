# miniPerl プロファイル

この文書は、Perl 5 のどの機能を残し、どの機能を捨てるかを一覧にする。
`docs/spec-v0.1.md` の要約であり、判断の理由を記録する。

## 1. 残すもの

| 領域 | 残す仕様 | 理由 |
|---|---|---|
| スカラー | 数値・文字列・`undef`、文字列/数値の自動変換 | Perl のデータ操作の基本 |
| 配列 | リスト、添字、負の添字、`$#a` | データ変換マクロの基本 |
| ハッシュ | key/value、`exists`、`delete`、`keys` | 構造化データの基本 |
| リファレンス | `\`、`[]`、`{}`、`->`、多次元、autovivification | ネストしたデータに必須 |
| コンテキスト | scalar / list / void、`wantarray`、リスト代入 | Perl の式言語の核 |
| サブルーチン | `sub`、`return`、`@_`、無名サブ、クロージャ、コードリファレンス | マクロの部品化 |
| 正規表現 | `m//` `s///` `tr///` `qr//`、`=~`、`$1`、`/g` `/i` `/m` `/s` `/x` | テキスト処理の核 |
| 制御 | `if` `unless` `while` `until` `for` `foreach`、文修飾子、`last` `next` `redo` | 実用プログラムに必須 |
| 演算子 | `==` と `eq` の区別、`.` `x` `..` `//`、論理演算子 | Perl の式言語 |
| 最小 OO | `bless`、`->method`、`@ISA`、`ref`、`__PACKAGE__`、`BEGIN` | perllens のコアを動かす |
| 内部モジュール | `use` / `require` / `use lib`（コンパイル時） | perllens の分割ソース |
| 例外 | `eval { }`、`die`、`warn`、`$@` | エラー処理 |
| データ | `Data::Dumper`、`JSON` / `JSON::PP` | データの保存・受け渡し |
| 出力 | `print` `say` `printf` `sprintf`、`STDERR` | マクロの出力 |

## 2. 簡略化して残すもの

| 項目 | 採用する意味 | 理由 |
|---|---|---|
| `scalar %h` | キー数 | Perl の bucket 文字列はマクロに無意味 |
| ハッシュ順 | 挿入順で決定的 | Perl の順序は不定。再現性を優先 |
| `$_` | ループ/`map`/`grep` ブロック内でレキシカル | 動的復元を避け、予測可能に |
| ファイルスコープの `my` | 隠しグローバルセル | トップレベル `sub` から参照可能に |
| 名前付き `sub` | トップレベル/パッケージのみ | ネストした named sub の奇妙な共有を避ける |
| `for $x (@a)` | 禁止。`for my $x` か `for (@a)` | 暗黙の `local` を避ける |
| Unicode | ソース UTF-8、文字列は文字単位 | 直感に合わせる |
| 正規表現の `\w \d \s` | ASCII | mruby-regexp と regexp2 の差を吸収 |
| 数値 | 64bit 整数 + 浮動小数 | Perl の IV/NV に寄せる |
| `sprintf` | 主要 conversion のみ | 実装コスト |
| `tr///` | 基本の範囲・`d`・`s` | 実装コスト |
| `sort` | stable、`$a/$b` は読み取り専用 | 決定的 |
| `each %h` | 開始時点のキーをスナップショット | 変更容易 |
| `die` | 位置情報付き。形式は近似 | ホスト向け |
| Data::Dumper | `Dumper` + 専用パーサ `Load` | `eval` なしでデータを読む |
| JSON | `JSON::PP` の最小互換 | go-mrbvm の JSON を利用 |

## 3. 捨てるもの

| 分類 | 捨てる機能 | 代替・方針 |
|---|---|---|
| ファイル I/O | `open` `close` `<>` `<FH>` `print FH` `glob` ファイルテスト | ホスト関数（v0.2）。v0.1 はコンパイルエラー |
| プロセス/OS | `system` backticks `fork` `exec` `kill` `chdir` `sleep` | ホスト関数（v0.2） |
| OO の拡張 | `SUPER` `AUTOLOAD` `DESTROY` `overload` `can` `isa` | 最小 OO のみ |
| 動的スコープ | `local` `state` | `my` と明示的な保存/復元 |
| シンボル | 型グロブ `*foo`、`%Foo::`、シンボリックリファレンス | レキシカルとリファレンスのみ |
| 動的コード | 文字列 `eval`、`require` の動的パス、`do FILE` | `eval { }` とデータパーサ |
| 外部モジュール | YAML、Getopt::Long、File::Basename、Encode、SVG、XML、Term::ShellUI | テストはスタブ。実装はホスト |
| 制御の奇形 | `given`/`when`、`~~`、`goto`、`caller`、`continue` ブロック | 通常の制御構文 |
| フォーマット | `format` 文、`write`、`select` | `sprintf` |
| 変換 | `pack`/`unpack`/`vec` | ホスト関数 |
| プラグマ | `use locale` `bytes` `integer` `re` | 固定プロファイル |
| 特殊変数 | `$!` `$?` `$$` `$0` 以外の多くの記号変数、`%ENV`、`@INC` | ホスト API |
| 正規表現の奇形 | `(?{})` `(??{})` `\K` `\G` `\N{}` `\R`、再帰、branch reset | 移植可能サブセット |
| シグネチャ | `sub f($x)`、プロトタイプ、属性 | `my ($x) = @_;` |

## 4. 意図的な非互換

- `scalar %h` はキー数（Perl は bucket 情報）
- ハッシュの反復順は挿入順（Perl は不定）
- `$_` はループ/ブロック内でレキシカル（Perl は動的）
- ファイルスコープの `my` は隠しグローバル（単一ファイル前提）
- `\w \d \s` は ASCII。Unicode は `\p{...}`
- 整数は 64bit を超えると浮動小数
- `sprintf` / `tr///` はサブセット
- **ファイル I/O は存在しない**
- OO は `bless` + `@ISA` + メソッドのみ
- 文字列 `eval` は存在しない。Data::Dumper は専用パーサで読む
- JSON は dualvar を再現しない。値の型で encode する
