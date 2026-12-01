# testdata

miniPerl の差分テスト一式です。

## 構成

```text
testdata/
├── stublib/          外部モジュールのテスト用スタブ
├── perlshim/         system Perl 側だけに足すテスト用シム
└── minip/            差分テスト本体
    ├── core/         式・データ・コンテキスト
    ├── control/      制御構文・例外
    ├── subs/         サブルーチン・クロージャ
    ├── regex/        正規表現
    ├── oo/           最小 OO
    ├── modules/      内部モジュール・組み込みデータモジュール
    ├── dumper/       Data::Dumper
    ├── json/         JSON / JSON::PP
    ├── integration/  yaml2seq / seq2yaml / perllens のコア
    └── negative/     未対応機能の診断
```

## 肯定テスト

```text
001_example/
├── main.pl        Perl 5 としても動くプログラム
├── stdout.txt     system Perl の出力（ゴールデン）
├── stderr.txt     任意。置いたテストだけ stderr も比較
├── exit.txt       任意。非 0 終了のときだけ
├── args.txt       任意。1 行 1 引数
└── lib/           任意。内部モジュール
```

- ファイル I/O は使わない。
- ハッシュ順に依存しない。`sort keys` を使う。
- オブジェクトアドレスを出さない。出す場合は `0x...` を正規化する。
- `Data::Dumper` の生文字列は比較しない。ロード後の構造を比較する。
- JSON の pretty / 浮動小数はパース後の構造を比較する。

## 負のテスト

```text
001_local/
├── main.pl        未対応構文
└── error.txt      期待する診断の部分文字列
```

`-miniperl` 指定時に、非 0 終了と診断の包含を確認する。

## 外部モジュールの扱い

`stublib/` のスタブを system Perl と miniPerl の両方に `-I` で渡す。

- `YAML.pm`: `YAML::Dump` / `YAML::Load` を Data::Dumper ベースで提供
- `Getopt/Long.pm`: `GetOptions` の使用サブセット
- `File/Basename.pm`: `basename` / `dirname`
- `Encode.pm`: `encode_utf8` / `decode_utf8` は no-op

`perlshim/DataDumperLoad.pm` は system Perl にだけ
`Data::Dumper::Load` / `LoadVars` を足す。中身はテスト用の `eval` シムであり、
miniPerl には入れない。

## 実行

```sh
make golden   # system Perl で stdout.txt / exit.txt を生成
make test     # Go のテスト + system Perl との差分
make test-miniperl MINIPERL=./bin/miniperl
```
