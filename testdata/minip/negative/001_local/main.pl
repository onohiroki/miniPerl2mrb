use strict;
use warnings;
my $x = 1;
{
    local $x = 2;
    print $x;
}
