package Air;
use strict;
use warnings;
use Glass;
@Air::ISA = qw(Glass);
sub new { bless { name => "AIR", index => 1, abbe => 0 }, shift }
1;
