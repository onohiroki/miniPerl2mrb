use strict;
use warnings;

my %h = (b => 2, a => 1, c => 3);
print join(",", sort keys %h), "\n";
print join(",", sort values %h), "\n";
print scalar(keys %h), "\n";
print scalar(%h), "\n";
print scalar(values %h), "\n";
print exists($h{a}) ? "exists\n" : "missing\n";
print exists($h{z}) ? "exists\n" : "missing\n";
my $v = delete $h{b};
print "$v|", join(",", sort keys %h), "\n";
my %count;
$count{x}++;
$count{x}++;
$count{y}++;
for my $k (sort keys %count) { print "$k=$count{$k}\n"; }
my @pairs;
while (my ($k, $v) = each %count) { push @pairs, "$k:$v"; }
print join(",", sort @pairs), "\n";

my %one = (z => 9);
my $key = each %one;
print defined($key) ? "key\n" : "none\n";
