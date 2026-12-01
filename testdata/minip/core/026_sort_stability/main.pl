use strict;
use warnings;

my @a = (
    { k => 1, v => "a" },
    { k => 1, v => "b" },
    { k => 0, v => "c" },
);
my @b = sort { $a->{k} <=> $b->{k} } @a;
print join(",", map { $_->{v} } @b), "\n";
