# 埋め込み

## 1. 基本

miniPerl はアプリケーションに組み込むマクロ言語として設計する。

- コンパイラは純 Go。cgo なし。
- 出力は RITE 04.00 の `.mrb`。
- 実行は go-mrbvm。
- ランタイム `perllib.mrb` はコンパイル時に埋め込む。
- ファイル I/O は v0.1 にはない。ホスト関数で提供する。

## 2. データの受け渡し

ホストとマクロのデータは JSON で渡すのが基本。

```go
irep, err := perl2mrb.Compile(ctx, src, perl2mrb.Options{
    FilePath: "macro.pl",
    Runtime:  perllib,
})
```

マクロ側:

```perl
use JSON;
my $input = JSON::PP->new->decode($ARGV[0]);
my $result = { ... };
print JSON::PP->new->canonical->encode($result), "\n";
```

- `@ARGV` はホストが設定する。
- `$0` はホストが設定する。
- 出力は標準出力・標準エラー出力。
- ファイルやネットワークはホスト関数（v0.2）。

## 3. Data::Dumper と JSON

- 新規データは JSON を推奨。
- 既存の Data::Dumper ダンプは `Data::Dumper::Load` / `LoadVars` で読む。
- `eval` は使わない。
- `Dumper` はデバッグ・旧形式の保存用。

## 4. サンドボックス

go-mrbvm の制限を使う。

- 命令数
- 実行時間
- コール深さ
- 出力サイズ
- メモリ
- 配列・ハッシュ・文字列のサイズ
- Fiber / Enumerator 数

正規表現はマッチタイムアウトを持つ。
`Data::Dumper` / `JSON` のパースにもサイズ制限をかける。

## 5. エラー

- コンパイルエラーは `file:line:col`。
- 実行時 `die` は `P::Die`。
- ホストの Go エラーは `P::Die` に変換する。
- `eval { }` で捕まえられる。
- `exit` は `P::Exit` としてホストが捕捉する。

## 6. 決定性

- ハッシュの反復は挿入順。
- `Dumper` はキーソート。
- `JSON` の `canonical` はキーソート。
- 時刻・乱数はホスト関数。
- ファイル I/O はないため、環境依存はホストが管理する。

## 7. v0.2 以降

- ホストファイル API: `open` / `<>` / `print FH` / `close` / `glob`
- ホスト OS API: `system` / `chdir` / backticks
- 外部モジュールのホスト実装: YAML / Getopt::Long / SVG / Term::ShellUI
- 実行時コンパイルのキャッシュ
- ストリーミング JSON
- パフォーマンス最適化
