# miniPerl 0.1 仕様

- 状態: v0.1 仕様（コンパイラ実装前）
- 対象 VM: mruby 4.1.1 / RITE 04.00（go-mrbvm を主系、C mruby を参照系）
- 文法の参考: Perl 5.34
- 位置づけ: Perl 5 の互換処理系ではなく、アプリケーション組み込み用の
  **Perl 5 風マクロ言語**

この文書は miniPerl 0.1 の規範仕様です。実装はこの文書に従います。
`docs/profile.md` は Perl 5 との取捨選択、`docs/testing.md` は差分テストの
契約を定めます。

## 0. スコープ

### 0.1 目的

`yaml2seq` / `seq2yaml` / `zmx2yaml` と `perllens` で使われている言語機能を
共通部分として抽出し、Go アプリケーションに安全に埋め込めるマクロ言語にする。

### 0.2 v0.1 に含めるもの

- スカラー、配列、ハッシュ、リファレンス、autovivification
- scalar / list / void コンテキスト
- `my` / `our`、レキシカルスコープ、クロージャ
- `sub`、`@_`、`return`、コードリファレンス、`wantarray`
- `if` / `unless` / `while` / `until` / `for` / `foreach` と文修飾子
- `last` / `next` / `redo`、ラベル
- `do { }`、`eval { }`、`die` / `warn`
- 正規表現 `m//` / `s///` / `tr///` / `qr//`
- 最小 OO: `bless`、`->method`、`@ISA`、`ref`、`__PACKAGE__`、`BEGIN`
- コンパイル時の内部 `.pm` モジュール読み込み
- `Data::Dumper`（`Dumper` と専用パーサ `Load` / `LoadVars`）
- `JSON` / `JSON::PP` の最小互換 API
- 標準出力・標準エラー出力、`@ARGV` / `$0` / `exit`

### 0.3 v0.1 に含めないもの

- 実行時のファイル I/O: `open`、`close`、`<>`、`<FH>`、`print FH`、
  `glob`、`-e` / `-f` / `-d` / `-x`、`chdir`
- プロセス・OS: `system`、backticks、`fork`、`exec`、`kill`、`sleep`
- 外部モジュール: YAML、Getopt::Long、File::Basename、Encode、SVG、JSON::XS、
  XML、Term::ShellUI など
- 文字列 `eval`（Data::Dumper のデータ読み込みも `eval` ではなく専用パーサ）
- `local`、`state`、`format` 文、`tie`
- `SUPER`、`AUTOLOAD`、`DESTROY`、`overload`、`can`、`isa`
- `given` / `when`、スマートマッチ `~~`、`goto`、`caller`
- 型グロブ、シンボルテーブル、シンボリックリファレンス
- `pack` / `unpack` / `vec`
- スレッド、ソケット、シグナル

外部モジュールはテスト時に `testdata/stublib/` のスタブで置き換えます。
スタブは外部モジュールの実装ではなく、テスト用の代替です。

## 1. 字句

### 1.1 ソース

- ソースは UTF-8。
- コメントは `#` から行末まで。`$#a` はコメントではない。
- 行頭 `=pod` / `=head` / `=over` / `=item` / `=begin` / `=for` から
  `=cut` までを POD として読み飛ばす。
- 最初の行が `#!` で始まる場合はコメントとして扱う。

### 1.2 数値

- 10進整数、浮動小数、指数表記
- `0x` 16進、`0b` 2進、`0` / `0o` 8進
- `_` 区切り
- 負数は単項 `-` で表す

### 1.3 文字列

- `'...'` 単一引用符。`\\` と `\'` のみエスケープ。
- `"..."` 二重引用符。補間とエスケープ。
- `q(...)` / `qq(...)` / `qw(...)`
- heredoc: `<<EOF`、`<<'EOF'`、`<<"EOF"`、`<<~EOF`
- 二重引用符内の補間:
  - `$name`、`${name}`、`@name`
  - `$name[index]`、`$name{key}`、`$ref->{key}`、`$ref->[index]`
  - `\n` `\t` `\r` `\f` `\b` `\a` `\e` `\\` `\"` `\$` `\@` `\%`
  - `\xHH`、`\x{...}`、`\cX`
- `@name` の文字列補間は要素を空白で連結する。

### 1.4 正規表現リテラル

- `m//`、`s///`、`tr///`、`y///`、`qr//`
- デリミタは任意。ペアデリミタ `{}` `[]` `()` `<>` はネスト可。
- 演算子とデリミタの間に空白を置かない。
- フラグ: `i` `m` `s` `x` `g` `r`。`e` は v0.1 では対象外。
- `//` は defined-or として扱う。空パターンは `m//` と明示する。

### 1.5 変数と識別子

- スカラー `$name`
- 配列 `@name`
- ハッシュ `%name`
- パッケージ変数 `$Foo::bar`、`@Foo::bar`、`%Foo::bar`
- 特殊変数は §4.3
- 配列の最後の添字 `$#name`、`$#{$ref}`
- デリファレンス `$$ref`、`@$ref`、`%$ref`、`$#$ref`
- パッケージ名 `Foo::Bar`
- 識別子は `[A-Za-z_][A-Za-z0-9_]*`

### 1.6 位置

- 行は 1 始まり。
- 列は行内の UTF-8 バイトオフセット（0 始まり）。
- 診断は `file:line:col` の形で出す。

## 2. 文

| 文 | 構文 | 備考 |
|---|---|---|
| ブロック | `{ stmt* }` | 新しいスコープ |
| if | `if (EXPR) BLOCK (elsif (EXPR) BLOCK)* (else BLOCK)?` | |
| unless | `unless (EXPR) BLOCK (else BLOCK)?` | |
| while | `while (EXPR) BLOCK` | |
| until | `until (EXPR) BLOCK` | |
| C 形式 for | `for (INIT; COND; STEP) BLOCK` | `INIT` は `my` 可 |
| foreach | `for/foreach my $x (LIST) BLOCK` | |
| foreach（無名） | `for/foreach (LIST) BLOCK` | `$_` に束縛 |
| last | `last LABEL?;` | ループ外はエラー |
| next | `next LABEL?;` | ループ外はエラー |
| redo | `redo LABEL?;` | ループ外はエラー |
| 文修飾子 | `STMT if EXPR;` など | `if/unless/while/until/for/foreach` |
| do | `do BLOCK`、`do BLOCK while EXPR` | 式としても使える |
| eval | `eval BLOCK` | ブロックのみ |
| sub | `sub NAME BLOCK`、`sub BLOCK` | 名前付きはトップレベル/パッケージのみ |
| return | `return EXPR?;` | サブ内のみ |
| package | `package NAME;` | 以降の名前空間 |
| use | `use NAME;`、`use NAME VERSION;`、`use lib "PATH";` | |
| require | `require NAME;` | 内部モジュールは eager |
| my | `my $x;`、`my @a;`、`my %h;`、`my ($x,$y) = ...;` | |
| our | `our $x;`、`our @a;`、`our %h;` | パッケージグローバル |
| BEGIN | `BEGIN BLOCK` | 起動時実行。制限付き |
| die | `die EXPR?;` | |
| warn | `warn EXPR?;` | |
| exit | `exit EXPR?;` | ホストが捕捉 |
| 式文 | `EXPR;` | void コンテキスト |

除外: `continue` ブロック、`given` / `when`、`format` 文、`local`、`state`。

### 2.1 ループの意味

- `while` / `until` は条件を毎回 scalar コンテキストで評価する。
- `for (LIST)` / `foreach (LIST)` はリストの各要素セルを `$_` に束縛する。
  `$_` への代入は元の要素を書き換える。
- `for my $x (LIST)` は `$x` を各要素セルに束縛する。これも元の要素を書き換える。
- `for $x (LIST)`（`my` なし）はコンパイルエラー。
- `last` / `next` / `redo` は最も内側のループ、またはラベル指定されたループに作用する。

### 2.2 文修飾子

- `EXPR if COND;` は `if (COND) { EXPR; }` と同じ。
- `EXPR unless COND;`、`EXPR while COND;`、`EXPR until COND;`、
  `EXPR for LIST;`、`EXPR foreach LIST;` も同様。
- 修飾子は 1 つだけ。連鎖はコンパイルエラー。

### 2.3 BEGIN

- `BEGIN { ... }` はコンパイル時に発見し、プログラム起動時、トップレベル文の
  前にソース順で実行する。
- `BEGIN` 内で使えるのは、リテラル、変数、`bless`、`ref`、算術、メソッド呼び出し、
  サブルーチン呼び出しなど、起動時に安全に実行できるもの。
- `BEGIN` 内の `use` / `require` は不可（コンパイル時に解決済み）。
- v0.1 では `BEGIN` の実行順はソース順。`use` の MODULE 読み込みは
  コンパイル時であり、`BEGIN` より前。

## 3. 式と演算子

優先順位は Perl 5 の `perlop` に従う。

### 3.1 項

- 数値、文字列、`q` / `qq` / `qw` / `qr`、正規表現リテラル、heredoc
- 変数、特殊変数
- `()`、`[]`、`{}`、`sub { ... }`、`do { ... }`、`eval { ... }`
- `\` リファレンス
- リスト演算子

### 3.2 後置

- `->` デリファレンス / メソッド呼び出し
- `[]` 添字
- `{}` ハッシュ添字
- `++` / `--`（前置・後置）

後置デリファレンス `->@*` / `->%*` / `->$*` / `->&*` は v0.1 では対象外。

### 3.3 単項

- `!`、`~`、`\`、単項 `+`、単項 `-`
- `scalar`、`defined`、`ref`、`bless`
- ファイルテストは v0.1 では対象外（ファイル I/O なし）
- 名前付き単項: `chomp`、`chop`、`lc`、`uc`、`lcfirst`、`ucfirst`、
  `length`、`abs`、`int`、`sqrt`、`sin`、`cos`、`log`、`exp`、
  `hex`、`oct`、`chr`、`ord`、`quotemeta`

### 3.4 二項

| 優先度 | 演算子 |
|---|---|
| 乗除 | `*` `/` `%` `x` |
| 加減・連結 | `+` `-` `.` |
| シフト | `<<` `>>` |
| 比較（数値） | `<` `>` `<=` `>=` `==` `!=` `<=>` |
| 比較（文字列） | `lt` `le` `gt` `ge` `eq` `ne` `cmp` |
| マッチ | `=~` `!~` |
| 論理 | `&&` `||` `//` |
| 範囲 | `..` `...` |
| 三項 | `? :` |

- `..` はリストコンテキストで範囲、scalar コンテキストで flip-flop。
- `...` も同様。リストコンテキストでは `..` と同じ範囲。
- 文字列レンジ `'A'..'Z'`、`'AA'..'ZZ'` をサポートする。
- ビット演算 `&` `|` `^` は整数に対してのみ。文字列ビット演算は対象外。
- `~~`（スマートマッチ）は対象外。

### 3.5 代入

- `=`、`+=`、`-=`、`*=`、`/=`、`%=`、`**=`、`.=`、`x=`、
  `&&=`、`||=`、`//=`、`<<=`、`>>=`、`&=`、`|=`、`^=`
- 右結合。
- 複合代入の左辺は 1 回だけ評価する。
- リスト代入 `($x, $y) = ...`、`@a = ...`、`%h = ...`。
- 末尾の配列による slurpy 代入 `my ($x, @rest) = ...` をサポート。
- 中間の slurpy は v0.1 では対象外。

### 3.6 カンマと低優先度

- `,` と `=>` はリスト演算子。
- `not`、`and`、`or`、`xor` は低優先度。
- `=>` の左辺が bareword の場合は文字列に自動クォートする。

### 3.7 リスト演算子

`print`、`say`、`printf`、`sprintf`、`push`、`pop`、`shift`、`unshift`、
`splice`、`join`、`split`、`sort`、`map`、`grep`、`keys`、`values`、
`each`、`exists`、`delete`、`reverse`、`substr`、`index`、`rindex`、
`die`、`warn`。

### 3.8 真偽値

偽: `undef`、`""`、`"0"`、`0`、`0.0`、空の配列、空のハッシュ。
真: それ以外。`"0.0"` は真。リファレンスは常に真。

### 3.9 数値と文字列

- `==` は数値比較、`eq` は文字列比較。
- `+` などは数値化、`.` は文字列化。
- `/` は常に浮動小数。
- `%` は C 風（被除数の符号）。
- `**` は `P::pow`。
- 64bit を超える整数は浮動小数へ。
- 浮動小数の文字列化は `%.15g` 相当。
- `undef` は数値 0、文字列 ""。
- `"abc" + 1` は 1（警告なし）。

## 4. 変数とコンテキスト

### 4.1 セルモデル

実行時の値は次のいずれか。

| 型 | 役割 |
|---|---|
| `P::Cell` | スカラー値の入れ物 |
| `P::AV` | セルの配列 |
| `P::HV` | キー → セルのハッシュ |
| `P::Sub` | コードリファレンス |
| `P::Object` | `bless` されたハッシュ/配列リファレンス |
| `P::Bool` | JSON の true/false |
| `P::Match` | 最後の正規表現マッチ |

- `my $x` は新しいセルを作る。
- `$x = EXPR` はセルの値を置き換える。
- `my @b = @a` は要素の値をコピーした新しいセルを作る。
- `f(@a)` は要素セルを `@_` に渡す（エイリアス）。
- `for (@a)` / `for my $x (@a)` は要素セルを束縛する。
- `map` / `grep` の `$_` は要素セルを束縛する。
- `\$x` はセルへのリファレンス。
- `\@a` / `\%h` はコンテナへのリファレンス。
- `[ ... ]` / `{ ... }` は新しいコンテナを作る。
- `\&name` はコードリファレンス。

### 4.2 コンテキスト

| 位置 | コンテキスト |
|---|---|
| `$x = EXPR` | scalar |
| `@a = EXPR`、`%h = EXPR`、`($x,$y)=EXPR` | list |
| サブ引数、`print`、`push`、`join` | list |
| `if` / `while` の条件 | scalar |
| 式文 | void |
| `return EXPR` | list（サブは常にリストを返す） |

- サブは隠し引数 `want`（0=void, 1=scalar, 2=list）を受け取る。
- サブは常にセルのリストを返す。呼び出し側が scalar なら最後の値。
- `scalar @a` は要素数、`scalar %h` はキー数。
- `scalar (1,2,3)` は 3。
- `wantarray` は `want` を返す。void では `undef`。

### 4.3 特殊変数

| 変数 | 意味 |
|---|---|
| `$_` | ループ/`map`/`grep` ブロック内はレキシカル。それ以外はグローバル |
| `@_` | 現在のサブの引数セル |
| `$a` / `$b` | `sort` ブロック内の比較対象。読み取り専用 |
| `$1`..`$n` | 最後の成功マッチのキャプチャ |
| `$&` | マッチ全体 |
| `` $` `` | マッチ前 |
| `$'` | マッチ後 |
| `$+` | 最後のキャプチャ |
| `%+` | 名前付きキャプチャ（v0.2。v0.1 では空） |
| `@-` / `@+` | マッチ開始/終了オフセット |
| `$@` | `eval` のエラー |
| `$0` | スクリプト名（ホスト設定） |
| `@ARGV` | 引数（ホスト設定） |
| `$!` | OS エラー文字列（現在は空文字列） |
| `$?` | 子プロセス終了ステータス（現在は 0） |
| `$$` | プロセス ID |
| `$.` | 入力行番号（現在は 0） |
| `$^O` | OS 名 |
| `$^X` | 実行ファイル名（`$0` と同等） |
| `%ENV` | 環境変数（初期値は空ハッシュ） |
| `@INC` | モジュール検索パス（初期値は空配列） |
| `%INC` | 読み込み済みモジュール（初期値は空ハッシュ） |
| `@ISA` | クラスの親クラス |
| `__PACKAGE__` | 現在のパッケージ名 |
| `__FILE__` | ソースファイル名 |
| `__LINE__` | 行番号 |

### 4.4 スコープ

- `my` はレキシカル。ブロックスコープ。
- `our` はパッケージグローバル。
- ファイルスコープの `my` は隠しグローバルセルとして実装し、トップレベルの
  名前付き `sub` から参照できる。
- 名前付き `sub` はファイル/パッケージのトップレベルだけ。
- 無名 `sub { ... }` はクロージャ。
- 名前付き `sub` のネストはコンパイルエラー。`my $f = sub { ... }` を使う。
- `local` / `state` は対象外。

### 4.5 Autovivification

- `$h{a}{b} = 1` は中間ハッシュを自動生成。
- `push @{ $h{a} }, 1` は `$h{a}` を配列refに。
- `@$names = ...` は undef の `$names` を配列refに。
- `%$hash` は undef を空ハッシュとして扱う。
- 読み出しだけでは autovivify しない（`exists` は false のまま）。

## 5. サブルーチン

- `sub name { ... }` はトップレベル/パッケージ。
- 定義は先頭にホイストし、定義前の呼び出しを可能にする。
- `@_` は呼び出し元のセルをエイリアスする。
- `return` はリストを返す。scalar コンテキストでは最後の値。
- 最後の式の値が暗黙の戻り値。
- `wantarray` はコンテキストを返す。
- 無名サブ `sub { ... }` はクロージャ。`OpLAMBDA`（strict Proc）で実装。
- `\&name` / `$code->(...)` をサポート。
- `SUPER` / `AUTOLOAD` / `DESTROY` / `overload` / プロトタイプ / 属性は対象外。

## 6. パッケージと最小 OO

### 6.1 パッケージ

- `package Foo;` は以降の名前空間を `Foo` にする。
- `package Foo::Bar;` も可。
- `main` が既定。
- `Foo::bar()` は `Foo` パッケージの `bar` を呼ぶ。
- `Foo::method($self, ...)` の完全修飾呼び出しをサポート。
- `__PACKAGE__` は現在のパッケージ名。

### 6.2 bless

```perl
my $obj = bless { x => 1 }, 'Point';
```

- 第 2 引数はクラス名の文字列。省略時は現在のパッケージ。
- ハッシュリファレンスと配列リファレンスを bless できる。
- `bless` は同じリファレンスを返す。

### 6.3 メソッド

- `$obj->method(@args)` は `ref($obj)` のクラスからメソッドを探す。
- `$class->method(@args)` はクラス名文字列からメソッドを探す。
- `@ISA` をたどる。単一/多重継承。深さ優先、`@ISA` の順。
- `SUPER::` は対象外。
- `can` / `isa` は対象外。

### 6.4 ref と文字列化

- `ref $obj` はクラス名。
- `ref $scalar_ref` は `SCALAR`。
- `ref $array_ref` は `ARRAY`。
- `ref $hash_ref` は `HASH`。
- `ref $code_ref` は `CODE`。
- `ref $qr` は `Regexp`。
- `ref $bool` は `JSON::PP::Boolean`。
- blessed オブジェクトの文字列化は `Class=HASH(0x...)` / `Class=ARRAY(0x...)`。

### 6.5 BEGIN と OO

- `BEGIN` は起動時、トップレベル文の前に実行する。
- `@ISA` の設定、シングルトンの初期化に使える。
- `BEGIN` 内の `use` / `require` は不可。

## 7. モジュール

- `use Foo::Bar;` / `require Foo::Bar;` はコンパイル時に
  `Foo/Bar.pm` を探して読み込む。
- 検索パス: ソースディレクトリ、`-I` パス、`use lib "path"` で追加されたパス。
- 読み込んだパッケージは同じプログラムにフラット化する。
- トップレベルコードは起動時に依存順で実行する。
- `use lib "path";` はコンパイル時の検索パス追加。
- `use strict;` / `use warnings;` / `use utf8;` は no-op。
- `use feature 'say';` は no-op（`say` を有効にするためだけ）。
  それ以外の feature はコンパイルエラー。
- `use Data::Dumper;` / `use JSON;` / `use JSON::PP;` は組み込み。
- 外部モジュールが見つからない場合はコンパイルエラー。
- テストでは `testdata/stublib/` のスタブを `-I` で先に読む。
- `import` / `EXPORT` は呼ばない。
- 循環 `use` はコンパイルエラー。

## 8. 組み込み関数

### 8.1 文字列

`length`、`substr`、`index`、`rindex`、`chomp`、`chop`、`lc`、`uc`、
`lcfirst`、`ucfirst`、`chr`、`ord`、`hex`、`oct`、`quotemeta`、
`sprintf`、`printf`

- `length` は文字数。
- `substr($s, $off, $len?)` は読み出し。4 引数の置換は v0.2。
- `chomp` は末尾の `\n` を 1 つ削る。引数なしは `$_`。
- `sprintf` / `printf` は §8.5。

### 8.2 配列・リスト

`push`、`pop`、`shift`、`unshift`、`splice`、`reverse`、`join`、`split`、
`sort`、`map`、`grep`、`scalar`

- `push @a, LIST`、`pop @a`、`shift @a`、`unshift @a, LIST`。
- `splice @a, OFFSET, LENGTH?, LIST?`。
- `reverse` は list コンテキストでリスト、scalar で文字列。
- `sort` はデフォルト文字列比較。`sort { ... } LIST` は `$a` / `$b` を使う。
- `sort` は stable。
- `map { ... } LIST` / `grep { ... } LIST` は `$_` を束縛。
- `map EXPR, LIST` / `grep EXPR, LIST` も可。
- `map` / `grep` の scalar コンテキストは結果数。
- `split /PATTERN/, EXPR, LIMIT?`。`split ' ', EXPR` は空白分割。
- `join SEP, LIST`。

### 8.3 ハッシュ

`keys`、`values`、`each`、`exists`、`delete`

- ハッシュの順序は挿入順（決定的）。
- `keys %h` は list でキー、scalar で数。
- `values %h` は list で値セル、scalar で数。
- `each %h` は list で (key, value)、scalar で key。
- `exists $h{k}` はセルの存在。
- `delete $h{k}` は削除して値を返す。
- 配列の `exists` / `delete` は v0.2。

### 8.4 参照・その他

`ref`、`bless`、`defined`、`undef`、`scalar`、`wantarray`

- `defined $x` は値が undef でない。
- `undef $x` はセルを undef に。
- `undef @a` / `undef %h` は空にする。

### 8.5 出力・書式

`print`、`say`、`printf`、`sprintf`、`warn`、`die`

- `print LIST` は各値を文字列化して連結し、標準出力へ。
- `say LIST` は末尾に改行。
- `printf FORMAT, LIST` / `sprintf FORMAT, LIST`。
- 対応 conversion: `%s` `%d` `%i` `%u` `%f` `%e` `%E` `%g` `%G`
  `%x` `%X` `%o` `%b` `%c` `%%`
- フラグ: `-` `+` `0` `#`、幅、精度。動的 FORMAT 可。
- `warn` は標準エラー出力へ。
- `die` は `P::Die` を投げる。

### 8.6 数学

`abs`、`int`、`sqrt`、`sin`、`cos`、`atan2`、`log`、`exp`、`**`

- `int` は 0 方向へ切り捨て。
- `%` は C 風。

## 9. 正規表現

### 9.1 構文

- `m//`、`s///`、`tr///`、`y///`、`qr//`
- `=~`、`!~`
- デフォルト対象 `$_`
- キャプチャ `$1`..`$n`、`$&`、`` $` ``、`$'`、`$+`、`@-`、`@+`
- フラグ `/i` `/m` `/s` `/x` `/g`
- `s///` の置換側で `$1`、`${name}`、`\U` `\L` `\u` `\l` `\E`
- `s///` はセルを書き換え、置換回数を返す。
- `m//g` はセルの `pos` を使って反復する。
- `tr///` は文字変換。範囲、`d`、`s` をサポート。

### 9.2 移植可能サブセット

サポート:

- リテラル、`.`、文字クラス、POSIX クラス
- `\d` `\w` `\s`（ASCII）、`\D` `\W` `\S`
- `\p{...}` / `\P{...}`（共通プロパティ）
- アンカー `^` `$` `\A` `\z` `\Z` `\b` `\B`
- 量指定子 `*` `+` `?` `{n,m}`、lazy `?`、possessive `+`
- グループ `(...)`、`(?:...)`、名前付き `(?<name>...)`
- 後方参照 `\1`、`\k<name>`
- 選択 `|`
- 先読み `(?=...)` `(?!...)`、後読み `(?<=...)` `(?<!...)`
- アトミックグループ `(?>...)`
- 条件 `(?(1)yes|no)`
- コメント `(?#...)`
- インラインフラグ `i` / `x`（`m` / `s` は演算子フラグを使う）

除外:

- `(?{ })` / `(??{ })`（コード実行）
- `\K`、`\G`
- `\N{...}`、`\R`、`\h`、`\v`
- 再帰 `(?R)`、`(?1)`、`\g<...>`
- branch reset `(?|...)`
- ロケール依存の文字クラス
- `s///e`、`s///r`

### 9.3 意味

- Perl の `^` / `$` は文字列アンカー。`/m` で行アンカー。
- Ruby/Onigmo の `^` / `$` は行アンカーなので、パターン変換で
  `/m` なしの `^` → `\A`、`$` → `\Z` に置換する。
- Perl の `/s`（dotall）は Ruby の `/m` に対応する。
- `\w` `\d` `\s` は ASCII に固定し、両 VM で一致させる。
- Unicode は `\p{...}` で明示する。

### 9.4 マッチ変数

- 成功時に `P::Match` をグローバルに保存する。
- `$1` などはそのマッチから読む。
- 失敗時は直前のマッチ変数を変更しない。
- `s///` は各置換でマッチ変数を更新する。

## 10. Data::Dumper

### 10.1 Dumper

```perl
my $dump = Dumper($data);
```

- 出力は Perl 5 として valid なデータ式。
- `$VAR1 = ...;`。複数引数は `$VAR1`、`$VAR2`。
- `undef`、数値、文字列（シングルクォート、`\` と `'` をエスケープ）。
- 配列 `[ ... ]`、ハッシュ `{ ... }`。
- ハッシュキーは常にクォートし、ソートして決定的に出力する。
- `bless( { ... }, 'Class' )` / `bless( [ ... ], 'Class' )`。
- 共有リファレンスと循環は、コンテナを先に作り、`$VAR1->{...} = ...` で
  接続する **Purity 形式**で出力する。
- コードリファレンス、Regexp、型グロブはエラー。

### 10.2 Load / LoadVars

```perl
my $value = Data::Dumper::Load($dump);
my $vars  = Data::Dumper::LoadVars($dump);
```

- `Load` は `$VAR1` の値（または最後の代入値）を返す。
- `LoadVars` は `{ VAR1 => ..., LENS_DATA => ... }` を返す。
- **`eval` は使わない**。専用のデータパーサで読む。
- 受け付ける文法:

```text
dump      := stmt*
stmt      := lvalue '=' expr ';'
lvalue    := var accessor*
expr      := scalar
           | 'undef'
           | array
           | hash
           | 'bless' '(' expr ',' string ')'
           | '\' expr
           | var accessor*
array     := '[' (expr (',' expr)*)? ','? ']'
hash      := '{' (expr '=>' expr (',' expr '=>' expr)*)? ','? '}'
var       := '$' NAME
accessor  := '->' ('{' key '}' | '[' index ']')
scalar    := number | string
```

- `stmt` の左辺は変数だけでなく、`$VAR1->{...}` / `$VAR1->[...]` の
  アクセサ経路も許す。これは `Data::Dumper::Purity` 形式の共有・循環
  接続を読むため。
- 2 パスで読む。先に変数のプレースホルダを作り、その後で充填する。
- これにより共有リファレンス、自己参照、循環を復元できる。
- `Load` は `$VAR1` が定義されていればその値を返し、なければ最後の
  代入値を返す。
- 上記以外の式、関数呼び出し、演算子、コードは拒否する。
- 文法外の入力は `Data::Dumper parse error` を含む診断で拒否する。
- Perl の標準 Data::Dumper 出力のうち、この文法に収まるものを読める。

### 10.3 eval との関係

- miniPerl 0.1 に文字列 `eval` はない。
- Data::Dumper の読み込みは `Load` / `LoadVars` で行う。
- perllens の `eval($dumped_data)` は、統合テストでは `LoadVars` に置き換える。
- `eval { ... }`（ブロック）は例外処理として使用できる。

## 11. JSON

### 11.1 互換ターゲット

Perl 5.14 以降コアの `JSON::PP` を互換ターゲットにする。
`JSON` と `JSON::PP` の両方の名前を同じ実装に割り当てる。

```perl
use JSON;
my $json = JSON->new->utf8->canonical;
my $text = $json->encode($data);
my $copy = $json->decode($text);

use JSON::PP;
my $text2 = JSON::PP->new->pretty->encode($data);
```

### 11.2 API

| API | v0.1 |
|---|---|
| `JSON->new` / `JSON::PP->new` | 対応 |
| `->utf8` | 対応（文字列は UTF-8 なので実質 no-op） |
| `->pretty` | 対応 |
| `->canonical` | 対応（キーをソート） |
| `->allow_nonref` | 対応 |
| `->allow_blessed` | 対応 |
| `->convert_blessed` | 対応（`TO_JSON` を呼ぶ） |
| `->encode($data)` | 対応 |
| `->decode($str)` | 対応 |
| `encode_json` / `decode_json` | 対応 |
| `JSON::PP::true` / `false` | 対応 |
| `JSON::PP::Boolean` | 対応 |
| `JSON::PP::is_bool` | 対応 |
| `relaxed` / `allow_singlequote` / `allow_barekey` | 対象外 |
| `indent` / `space_before` / `space_after` | 対象外（`pretty` のみ） |
| インクリメンタルパーサ | 対象外 |

### 11.3 変換

encode:

| 値 | JSON |
|---|---|
| `undef` | `null` |
| `P::Bool` true/false | `true` / `false` |
| 整数 | 数値 |
| 浮動小数 | 数値 |
| 文字列 | 文字列 |
| `P::AV` | 配列 |
| `P::HV` | オブジェクト |
| `P::Cell` | 中身を展開 |
| `P::Object` | `allow_blessed` / `convert_blessed` に従う |
| コードリファレンス / Regexp | エラー |

decode:

| JSON | miniPerl |
|---|---|
| object | `P::HV` |
| array | `P::AV` |
| string | 文字列セル |
| number | 整数/浮動小数セル |
| true / false | `P::Bool` |
| null | `undef` |

### 11.4 非互換

- Perl の dualvar（数値/文字列フラグ）は再現しない。値の型で encode する。
  `"1"` は文字列、`1` は数値。
- 浮動小数の表記は JSON::PP と一致しない場合がある。比較はパース後で行う。
- `pretty` の空白は JSON::PP と一致しない場合がある。比較はパース後で行う。
- blessed の `allow_blessed` / `convert_blessed` は近似。
- `JSON` モジュールの `to_json` / `from_json` は v0.1 では対象外
  （`JSON::PP` の API に合わせる）。
- `JSON::XS` 固有の最適化・オプションは対象外。

## 12. 標準出力・標準エラー・CLI

- `print` / `say` / `printf` は標準出力。
- `warn` / `print STDERR` は標準エラー。
- `@ARGV` はホストが設定する文字列の配列。
- `$0` はホストが設定するスクリプト名。
- `exit` は `P::Exit` を投げ、ホストが終了コードとして扱う。
- **ファイル I/O はない**。`open`、`<>`、`<FH>`、`print FH`、`close`、
  `glob`、`-e` / `-f` / `-d` / `-x`、`chdir`、`system`、backticks は
  コンパイルエラー。
- コンパイル時の `.pm` 読み込みはファイル I/O に含めない。

## 13. 例外

- `die` は `P::Die` を投げる。
- `eval { ... }` は `P::Die` を捕まえ、`$@` にペイロードを保存する。
- 成功時は `$@ = ""`。
- `eval` はエラー時、scalar で `undef`、list で空リストを返す。
- `warn` は標準エラーへ。
- ホストの Go エラーは `P::Die` に変換する。
- `exit` は `P::Exit` 例外としてホストが捕捉する。

## 14. 診断

- コンパイルエラーは `file:line:col: error: message`。
- 可能なら `hint:` を付ける。
- 未対応機能は「未対応」と明示し、代替案を出す。
- コンパイルエラーがあるプログラムのバイトコードは生成しない。
- パニックしない。fuzz テストで確認する。

### 14.1 代表的な診断

`testdata/minip/negative/` は次の部分文字列を期待する。

| 機能 | 診断 |
|---|---|
| `local` | `local is not supported` |
| `state` | `state is not supported` |
| 文字列 `eval` | `string eval is not supported` |
| `format` 文 | `format is not supported` |
| `tie` | `tie is not supported` |
| `SUPER` | `SUPER is not supported` |
| `AUTOLOAD` | `AUTOLOAD is not supported` |
| `overload` | `overload is not supported` |
| `given` / `when` | `given/when is not supported` |
| スマートマッチ | `smartmatch is not supported` |
| 未解決の外部モジュール | `module NAME not found` |
| 型グロブ | `typeglob is not supported` |
| シンボリックリファレンス | `symbolic reference is not supported` |
| `goto` | `goto is not supported` |
| `caller` | `caller is not supported` |
| `pack` | `pack is not supported` |
| ファイル I/O | `file I/O is not supported` |
| `system` | `system is not supported` |
| backticks | `backticks are not supported` |
| `continue` ブロック | `continue block is not supported` |
| ハッシュスライス | `hash slice is not supported` |
| 後置デリファレンス | `postfix dereference is not supported` |
| ファイルテスト | `file tests are not supported` |
| `chdir` | `chdir is not supported` |
| Data::Dumper の非データ | `Data::Dumper parse error` |

## 15. 実行時と埋め込み

- コンパイラは純 Go。`go-mrbc/bytecode` で RITE 04.00 を生成する。
- ランタイム `perllib.mrb` をコンパイル時に埋め込む。
- 実行は go-mrbvm（主系）と mruby 4.1.1（参照系）。
- 出力末尾に `META` セクション（`IREP → DBG → LVAR → META → END`）を持ち、
  ヘッダコンパイラ名は `PERL`、バージョンフィールドは `0000`。payload は
  `rite-meta/1` で `language=perl`、`compiler=miniperl2mrb`、
  `compiler_version`、`requires=perllib`、`embedded=perllib` を記録する。
- ホストは `JSON` でデータを渡す。ファイル I/O はホスト関数で提供する（v0.2）。
- サンドボックス: 命令数、時間、深さ、出力、メモリ、配列/ハッシュ/文字列サイズ。
- 決定性: ハッシュは挿入順、`Dumper` はキーソート、時刻・乱数はホスト提供。

## 16. テスト契約

- 肯定テストは Perl 5 としても動く `.pl`。
- 各テストは `stdout.txt` と比較する。
- 終了コードは `exit.txt`（省略時 0）と比較する。
- 外部モジュールは `testdata/stublib/` のスタブで置き換える。
- Data::Dumper の `Load` は、system Perl 側だけ `testdata/perlshim/` の
  `eval` シムを使い、miniPerl 側は専用パーサを使う。
- ファイル I/O を使うテストは書かない。
- 負のテストは `error.txt` に期待する診断の部分文字列を書く。

## 17. 非目標

- CPAN 互換
- Perl 5 の完全な文法
- ファイル I/O、プロセス、ネットワーク、スレッド
- 型グロブ、シンボルテーブル、`local`、`state`、`format`、`tie`
- `SUPER`、`AUTOLOAD`、`DESTROY`、`overload`
- 文字列 `eval`
- JIT、最適化コンパイラ
