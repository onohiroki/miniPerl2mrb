package File::Basename;

use strict;
use warnings;

# Test stub. Import/export is deliberately not supported; callers use
# File::Basename::basename(...) and File::Basename::dirname(...).

sub basename {
    my ($path) = @_;
    return "" unless defined $path;
    $path =~ s{.*/}{}s;
    return $path;
}

sub dirname {
    my ($path) = @_;
    return "." unless defined $path;
    if ($path =~ m{\A(.*)/[^/]*\z}s) {
        my $dir = $1;
        return "/" if $dir eq "";
        return $dir;
    }
    return ".";
}

1;
