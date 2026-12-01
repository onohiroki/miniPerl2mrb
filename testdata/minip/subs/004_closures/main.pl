use strict;
use warnings;

my $make = sub {
    my ($n) = @_;
    return sub { $n++ };
};
my $c1 = $make->(10);
my $c2 = $make->(20);
print $c1->(), ",", $c1->(), ",", $c2->(), "\n";

my $x = 1;
my $inc = sub { $x++; };
$inc->();
$inc->();
print "$x\n";

my $code = sub {
    my ($a, $b) = @_;
    return $a + $b;
};
print $code->(2, 3), "\n";
