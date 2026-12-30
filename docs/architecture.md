# Architecture

## 1. パイプライン

```text
Perl 風ソース (.pl)
    |
    v
internal/syntax
    lexer（sigil・正規表現・heredoc・補間）
    parser（手書きサブセット文法）
    ast
    |
    v
internal/sema
    スコープ、コンテキスト、lvalue、
    パッケージ、OO、モジュール解決
    |
    v
internal/codegen
    irep 構築、セル、レジスタ、制御構文、catch
    |
    v
github.com/onohiroki/go-mrbc/bytecode
    RITE 04.00
    |
    v
perl2mrb / .mrb
    |
    +-- go-mrbvm（主系）
    +-- mruby 4.1.1（参照系）
            +
        perllib.mrb（P ランタイムを埋め込み）
```

## 2. パッケージ構成

| パッケージ | 責務 |
|---|---|
| `perl2mrb`（ルート） | 公開 API: `Compile` / `Check` / `Options` |
| `internal/syntax/token` | トークン定義 |
| `internal/syntax/lexer` | 字句解析 |
| `internal/syntax/parser` | 構文解析 |
| `internal/syntax/ast` | AST |
| `internal/sema` | スコープ、コンテキスト、lvalue、OO、モジュール |
| `internal/codegen` | irep、レジスタ、制御構文、catch |
| `runtime/perl` | P::Cell / P::AV / P::HV / P::Object / P::Regex / P::Dumper / P::JSON |
| `cmd/perl2mrb` | CLI |
| `cmd/perlcompat` | Perl 5 との差分テストランナー |
| `testdata` | テストプログラム、スタブ、ゴールデン |

## 3. フロントエンド

Perl のパーサは流用しない。手書きのサブセットパーサにする。

- レキサーは `expect_operand` 状態を持ち、`/` を除算か正規表現か判定する。
- `{` は項位置ではハッシュリファレンス、ブロックキーワード直後ではブロック。
- ユーザー定義サブとホスト関数の呼び出しは括弧必須。リスト演算子だけ括弧なしを許可。
- 文修飾子は 1 つだけ。
- `for $x` は禁止。
- 位置は `file:line:col`。

## 4. セルモデル

実行時のスカラー・配列要素・ハッシュ値・`@_` はセルで表す。

| 型 | 役割 |
|---|---|
| `P::Cell` | スカラー値 |
| `P::AV` | セルの配列 |
| `P::HV` | キー → セル |
| `P::Sub` | コードリファレンス |
| `P::Object` | blessed ハッシュ/配列 |
| `P::Bool` | JSON の true/false |
| `P::Match` | 最後のマッチ |

- 代入は値のコピー。
- 引数渡し・`foreach`・`map`/`grep` はセルを共有。
- `\$x` はセルへの参照。
- `[ ... ]` / `{ ... }` は新しいコンテナ。

## 5. コンテキスト

- `compileExpr(expr, ctx)` の `ctx` は scalar / list / void。
- サブは `(args, want)` を受け取り、常にセルのリストを返す。
- scalar 呼び出しは最後の値、list 呼び出しはそのまま。
- `wantarray` は `want` を読む。

## 6. コード生成

- ルート irep: ランタイム実行、`BEGIN`、サブ定義ホイスト、トップレベル文。
- サブ/無名サブ/ソートブロックごとに子 irep。
- `OP_ENTER` は required=2（引数リスト、want）。
- 名前付きサブは `OP_TDEF` でマングル名を定義。
- 無名サブは `OP_LAMBDA`。
- `sort` コンパレータは `OP_BLOCK` + `OP_SENDB`。
- `if` / `while` は `P::truthy` + `JMPIF` / `JMPNOT`。
- `foreach` / `map` / `grep` はインラインループ。
- `eval {}` は `CatchRescue` + `$@`。
- `die` は `P::die` が `P::Die` を raise。
- `DBG` に Perl の行、`LVAR` に変数名。

## 7. OO

- `bless` は `P::HV` / `P::AV` にクラスタグを付ける。
- メソッド表は `Class::method` をキーにする。
- `@ISA` を深さ優先でたどる。
- `SUPER` / `AUTOLOAD` / `overload` はない。
- `ref` はクラスタグを返す。
- 文字列化は `Class=HASH(0x...)`。

## 8. モジュール

- `use` / `require` はコンパイル時に `.pm` を読む。
- 検索パス: ソースディレクトリ、`-I`、`use lib`。
- パッケージをフラット化し、トップレベルコードを依存順に実行。
- `use strict` / `warnings` / `utf8` は no-op。
- `Data::Dumper` / `JSON` / `JSON::PP` は組み込み。
- 外部モジュールはテストでは `testdata/stublib` のスタブ。

## 9. 正規表現

- コンパイラはパターン文字列とフラグを渡すだけ。
- パターン変換はランタイム（Ruby）で行う。
  - Perl の `^` / `$` を `/m` なしで `\A` / `\Z` に変換
  - Perl の `/s` を Ruby の `/m` に変換
  - `\w` `\d` `\s` を ASCII クラスに展開
- リテラルパターンは起動時に一度コンパイル。
- `m//` は `P::Match` を保存し、`$1` などはそこから読む。

## 10. データモジュール

### Data::Dumper

- `Dumper` は Perl 5 として valid なデータ式を出力。
- 共有リファレンスと循環は Purity 形式（`$VAR1->{...} = ...`）で出力。
- `Load` / `LoadVars` は専用パーサ。`eval` は使わない。
- 2 パスで共有リファレンス・循環を復元。
- 左辺は変数だけでなくアクセサ経路も許す。
- 受け付ける文法は `docs/spec-v0.1.md` §10。

### JSON

- go-mrbvm の `JSON` をラップする。
- `JSON` / `JSON::PP` の最小互換 API。
- `P::AV` / `P::HV` / `P::Cell` / `P::Object` / `P::Bool` を変換。
- `TO_JSON` を `convert_blessed` で呼ぶ。
- `canonical` はキーソート、`pretty` は pretty_generate。

## 11. ファイル I/O

v0.1 にはない。

- 実行時ファイル I/O はコンパイルエラー。
- コンパイル時の `.pm` 読み込みだけ許可。
- 標準出力・標準エラー出力はホストが制御。
- `@ARGV` / `$0` / `exit` はホストが設定・捕捉。

## 12. 埋め込み

- コンパイラは純 Go。
- `perllib.mrb` をコンパイル時に埋め込む。
- ホストは `JSON` でデータを受け渡す。
- ファイル I/O が必要になったら、ホスト関数として v0.2 で追加する。
- サンドボックス: 命令数、時間、深さ、出力、メモリ、コンテナサイズ。

RITE 出力はヘッダコンパイラ名 `PERL`、バージョンフィールド `0000` を持ち、
`META` セクション（`IREP → DBG → LVAR → META → END`）に共有の
`rite-meta/1` payload を記録する。

```text
rite-meta/1
language=perl
compiler=miniperl2mrb
compiler_version=0.4.0
requires=perllib
embedded=perllib
```

`perl2mrb.CompileBytes` / `perl2mrb.DumpBinary` がこれらを付与し、
`perl2mrb.ReadMetadata` で irep をデコードせず読み取れる。
`perllib.mrb` 自体は go-mrbc で生成する内部ランタイム成果物であり、
miniPerl プログラムの出力は `PERL` メタデータを持つ。

## 13. 依存

```text
perl2mrb ----imports----> go-mrbc/bytecode
perl2mrb ----no import---> go-mrbc/internal/*
perl2mrb ----no import---> go-mrbvm
```

共有する契約は RITE 04.00 と `bytecode` パッケージ。
go-mrbc の内部 IR / コンパイラは使わない。
