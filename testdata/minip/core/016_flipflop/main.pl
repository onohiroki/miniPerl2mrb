use strict;
use warnings;

my @lines = ("before", "SO start", "inside", "SI end", "after", "SO again", "x", "SI done", "last");
for my $line (@lines) {
    if ($line =~ /^SO/ ... $line =~ /^SI/) {
        print "in:$line\n";
    }
}
