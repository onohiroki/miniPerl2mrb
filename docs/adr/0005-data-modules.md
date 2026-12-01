# ADR 0005: Data::Dumper と JSON を組み込みにする

- 状態: Accepted
- 日付: 2026-11-30

## 背景

- `yaml2seq` / `seq2yaml` は Data::Dumper をデバッグと保存に使う。
- `perllens` は Data::Dumper の `eval($dumped_data)` でデータを読む。
- perllens は JSON と `TO_JSON` も使う。
- go-mrbvm には JSON がある。

## 決定

### Data::Dumper

- `Dumper` を組み込みにする。
- 読み込みは `Load` / `LoadVars` の**専用データパーサ**にする。
- 文字列 `eval` は入れない。
- パーサは 2 パスで共有リファレンス・自己参照・循環を復元する。
- 受け付ける文法はデータ式だけ。関数呼び出しは `bless` のみ。

### JSON

- `JSON` / `JSON::PP` の最小互換 API を組み込みにする。
- 互換ターゲットはコアの `JSON::PP`。
- `canonical` / `pretty` / `allow_nonref` / `allow_blessed` /
  `convert_blessed` / `TO_JSON` をサポート。
- `P::JSON` が go-mrbvm の JSON をラップする。

## 結果

- 新規データは JSON、旧形式は Data::Dumper で扱える。
- `eval` なしでデータを読める。
- dualvar など Perl 固有の型フラグは再現しない。
- 外部モジュールはテストではスタブで置き換える。
