# ADR 0004: v0.1 ではファイル I/O を入れない

- 状態: Accepted
- 日付: 2026-11-30

## 背景

`yaml2seq` / `seq2yaml` / `perllens` はファイルを読むが、miniPerl は
アプリケーション組み込みのマクロ言語であり、ファイル I/O はホストの
ケイパビリティに属する。

## 決定

v0.1 では実行時ファイル I/O を入れない。

- `open` / `close` / `<>` / `<FH>` / `print FH` / `glob`
- ファイルテスト `-e` / `-f` / `-d` / `-x`
- `system` / `chdir` / backticks

残す:

- `print` / `say` / `printf` / `sprintf`
- `warn` / `print STDERR`
- `@ARGV` / `$0` / `exit`（ホスト設定）
- コンパイル時の `.pm` 読み込み

## 結果

- マクロはファイルに触れない。
- ホストは JSON でデータを渡す。
- `yaml2seq` / `perllens` のコアは、ファイル I/O を除いた関数として
  テストする。
- ファイル I/O は v0.2 でホスト API として追加する。
