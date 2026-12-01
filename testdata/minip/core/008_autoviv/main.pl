use strict;
use warnings;

my %h;
$h{a}{b}[0] = 10;
push @{ $h{a}{b} }, 20;
print $h{a}{b}[0] + $h{a}{b}[1], "\n";
my $names;
@$names = qw(A B C);
print join(",", @$names), "\n";
my $hash;
%$hash = (x => 1);
print join(",", sort keys %$hash), "\n";
my %e;
print exists($e{missing}) ? "yes" : "no", "\n";
print exists($h{a}) ? "yes" : "no", "\n";
