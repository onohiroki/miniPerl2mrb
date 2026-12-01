package Child;
use strict;
use warnings;
@Child::ISA = qw(Base);
sub new {
    my $class = shift;
    return SUPER::new($class, @_);
}
