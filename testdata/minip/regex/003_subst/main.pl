use strict;
use warnings;

my $s = "one two three";
my $n = ($s =~ s/two/2/);
print "$s|$n\n";

my $t = "a1 b2 c3";
my $c = ($t =~ s/(\w)(\d)/$2$1/g);
print "$t|$c\n";

my $u = "xxx";
$u =~ s/x/y/g;
print "$u\n";

my $v = "abc";
$v =~ s/(a)(b)/$2$1/;
print "$v\n";
