package Base;
use strict;
use warnings;
sub new { bless { name => $_[1] }, $_[0] }
sub name { $_[0]->{name} }
1;
