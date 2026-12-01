package Lens;
use strict;
use warnings;
use Glass;
use Surface;
sub new {
    my ($class, $name) = @_;
    bless { name => $name, surfaces => [] }, $class;
}
sub name { $_[0]{name} }
sub add_surface {
    push @{$_[0]{surfaces}}, $_[1];
    return $_[1];
}
sub surfaces { $_[0]{surfaces} }
sub last_surface { $_[0]{surfaces}[-1] }
1;
