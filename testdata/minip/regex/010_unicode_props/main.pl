use strict;
use warnings;
use utf8;

my $s = "日本語abc";
my @m = $s =~ /\p{Han}/g;
print scalar(@m), "\n";
print(($s =~ /\p{Hiragana}/) ? "hira\n" : "nohira\n");
print(($s =~ /\p{L}+/) ? "letter\n" : "noletter\n");
