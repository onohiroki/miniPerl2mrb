use strict;
use warnings;

{
    package ListObj;
    sub new { bless [ @_[1..$#_] ], $_[0] }
    sub get { $_[0]->[$_[1]] }
    sub size { scalar @{$_[0]} }
}
my $l = ListObj->new(1, 2, 3);
print $l->size, "|", $l->get(1), "\n";
