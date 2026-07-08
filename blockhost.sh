#!/usr/bin/env sh

if [[ "$1" != "list_blocked" ]]; then
	if ! expr "$2" : '[0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*$' >/dev/null; then
		echo Second argument must be an IP Address
		exit 1
	fi
fi

COMMENT=block_host_$2

case $1 in
	block)
		nft insert rule inet fw4 input ip protocol udp ip saddr $2 drop comment $COMMENT 
		nft insert rule inet fw4 forward ip saddr $2 counter drop comment $COMMENT
		nft insert rule inet fw4 output  ip saddr $2 counter drop comment $COMMENT 	
		echo Host $2 blocked
		;;
	unblock)		
		for i in $(nft -a list  ruleset| grep $COMMENT | grep $2 | awk '{print $NF}'); do
			echo Deleting $i
			nft delete rule inet fw4 input  handle $i  2>/dev/null
			nft delete rule inet fw4 forward handle $i 2>/dev/null
			nft delete rule inet fw4 output handle $i  2>/dev/null
		done
		;;
	list_blocked)
		nft -a list  ruleset| grep -o 'block_host_[0-9.]*' | cut -d_ -f 3 | sort | uniq
		;;
	*)
		echo First argument must be block, unblock or list_blocked
		exit 1
		;;
esac



