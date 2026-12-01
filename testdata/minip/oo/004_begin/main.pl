use strict;
use warnings;

{
    package Singleton;
    my $instance;
    BEGIN { $instance = bless { n => 0 }, __PACKAGE__; }
    sub get { return $instance; }
    sub inc { $_[0]->{n}++; return $_[0]->{n}; }
}
my $s = Singleton::get();
print ref($s), "|", $s->inc(), "|", $s->inc(), "\n";
