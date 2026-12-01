use strict;
use warnings;

{
    package Item;
    sub new { bless { name => $_[1] }, $_[0] }
    sub name { $_[0]->{name} }
}
my %box = (
    first  => Item->new("a"),
    second => Item->new("b"),
);
for my $k (sort keys %box) {
    print "$k:", $box{$k}->name, "\n";
}
