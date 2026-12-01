use strict;
use warnings;

my @a = (3, 1, 2);
my @sorted = sort { $a <=> $b } @a;
print join(",", @sorted), "\n";
my @str = sort qw(banana apple cherry);
print join(",", @str), "\n";
my @mapped = map { $_ * 10 } @a;
print join(",", @mapped), "\n";
my @grepped = grep { $_ % 2 } @a;
print join(",", @grepped), "\n";
my @words = qw(a bb ccc);
my @lens = map { length($_) } @words;
print join(",", @lens), "\n";
my $count = grep { $_ > 1 } @a;
print "$count\n";
my @rev = reverse @a;
print join(",", @rev), "\n";
print scalar(reverse "abc"), "\n";
my @copy = @a;
for my $v (@copy) { $v = 0; }
print join(",", @a), "|", join(",", @copy), "\n";
