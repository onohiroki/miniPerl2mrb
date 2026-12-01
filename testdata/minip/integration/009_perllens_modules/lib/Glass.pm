package Glass;
use strict;
use warnings;
sub new {
    my ($class, %a) = @_;
    bless { name => $a{name}, index => $a{index}, abbe => $a{abbe} }, $class;
}
sub name { $_[0]{name} }
sub index { $_[0]{index} }
1;
