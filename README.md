# miniPerl2mrb

Perl 5 風のマクロ言語 **miniPerl** を mruby 4.1.1 のバイトコード（RITE 04.00）へ
コンパイルする、純 Go のコンパイラプロジェクトです。実行系は
[`go-mrbvm`](https://github.com/onohiroki/go-mrbvm)、バイトコード生成は
[`go-mrbc/bytecode`](https://github.com/onohiroki/go-mrbc) を利用します。
v0.4.0 では `go-mrbc` v0.4.0 と `go-mrbvm` v0.4.0 を前提とします。

miniPerl は Perl 5 の互換処理系ではありません。アプリケーションに組み込む
マクロ言語として、Perl 5 の**データモデルと式言語**だけを残した閉じた言語です。

## いまの状態

**v0.1 の仕様と差分テスト一式を先行整備しています。コンパイラ本体はこれからです。**

- 仕様書: `docs/spec-v0.1.md`
- 取捨選択: `docs/profile.md`
- 構成: `docs/architecture.md`
- テスト方針: `docs/testing.md`
- ロードマップ: `docs/roadmap.md`
- テスト: 肯定 119 本 + 負 27 本（`testdata/minip/`）
- テストランナー: `cmd/perlcompat/`

## 主要な決定

- **ファイル I/O は v0.1 に入れない**。`open` / `<>` / `print FH` / `close` /
  ファイルテスト / `system` / backticks は対象外。標準出力・標準エラー出力と
  `@ARGV` / `$0` / `exit` だけをホストが提供する。
- **最小 OO は v0.1 に入れる**。`bless`、`->method`、`@ISA`、`ref`、
  `__PACKAGE__`、`BEGIN`、内部 `.pm` モジュール。
- **Data::Dumper は組み込み**。`Dumper` と、`eval` を使わない専用データパーサ
  `Load` / `LoadVars` を持つ。
- **JSON は組み込み**。`JSON` / `JSON::PP` の最小互換 API。
- **文字列 eval は入れない**。Data::Dumper のデータ読み込みも `eval` ではなく
  専用パーサで行う。
- **外部モジュールは実装しない**。テストでは `testdata/stublib/` のスタブで
  置き換える。

## バイトコードメタデータ

`perl2mrb.CompileBytes` と `cmd/miniperl` が書き出す RITE バイトコードは、
ヘッダのコンパイラ名に `PERL`、バージョンフィールドに `0000` を設定し、
`IREP → DBG → LVAR → META → END` の順で `META` セクションを付けます。
META の payload は共有の `rite-meta/1` 形式です。

```text
rite-meta/1
language=perl
compiler=miniperl2mrb
compiler_version=0.4.0
requires=perllib
embedded=perllib
```

- `requires=perllib` はランタイムが必要であることを示します。
- `embedded=perllib` はランタイムを同じ `.mrb` に埋め込んでいることを示します（現状は常に埋め込み）。
- `module=NAME` は将来 `-m` によるプリコンパイルドモジュール出力を追加したときに付与します。

`perl2mrb.ReadMetadata(data)` で実行前に META を読み取れます。低レベルの
`bytecode.DumpBinary` は互換性のため `HSMK`・META なしのままです。

## テストの実行

```sh
make golden   # system Perl で stdout.txt / exit.txt を生成
make test     # system Perl とゴールデンを比較（いまは Perl のみ）
```

将来 miniPerl の CLI ができたら、次のように同じテストを miniPerl でも実行します。

```sh
go run ./cmd/perlcompat -miniperl ./bin/miniperl
```

## リポジトリ構成

```text
miniPerl2mrb/
├── cmd/perlcompat/       差分テストランナー
├── docs/                 仕様・設計・テスト方針
├── testdata/
│   ├── stublib/          外部モジュールのテスト用スタブ
│   ├── perlshim/         system Perl 側だけに足すテスト用シム
│   └── minip/            差分テストプログラム
└── Makefile
```

## 非目標

CPAN 互換、Perl 5 の完全な文法、ファイル I/O、プロセス・ネットワーク、
スレッド、型グロブ、シンボルテーブル、`local`、`state`、`format`、`tie`、
`SUPER`、`AUTOLOAD`、`overload`、文字列 `eval` は対象外です。

## 借用・引用しているもの

- `testdata/perl_intro/`: [learnbyexample/Perl_intro](https://github.com/learnbyexample/Perl_intro) の `perl_programs/` にあるサンプルスクリプトの一部を、`perlcompat` 用テストケースとして取り込んでいます。元の著作物は Sundeep Agarwal によるもので、[CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/) で提供されています。比較テスト用に、ハッシュ表示順の `sort` 化や乱数の固定化など、決定的に実行するための最小限の調整を加えています。詳細は `testdata/perl_intro/README.md` を参照してください。
