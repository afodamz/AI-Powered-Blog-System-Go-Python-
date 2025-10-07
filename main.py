import sqlite3
import json
import logging
import re
from typing import Dict, List, Any, Optional, Tuple
import os
from datetime import datetime
from dotenv import load_dotenv

# Import AI providers
try:
    from openai import OpenAI
    OPENAI_AVAILABLE = True
except ImportError:
    OPENAI_AVAILABLE = False

try:
    import google.generativeai as genai
    GEMINI_AVAILABLE = True
except ImportError:
    GEMINI_AVAILABLE = False

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

class BlogAISQL:
    def __init__(self, db_path="blog.db", api_key=None, provider="gemini"):
        self.db_path = db_path
        self.provider = provider.lower()
        
        # Initialize AI client based on provider
        self.client = None
        self.api_key = None
        
        if self.provider == "gemini":
            self._init_gemini(api_key)
        elif self.provider == "openai":
            self._init_openai(api_key)
        else:
            print(f"⚠️  Unknown provider: {provider}")
            print("   Supported providers: 'gemini' (default), 'openai'")
            # Fallback to gemini if available
            if GEMINI_AVAILABLE:
                self._init_gemini(api_key)
            elif OPENAI_AVAILABLE:
                self._init_openai(api_key)
        
        self.db_schema = self._get_database_schema()
        self.sample_data = self._get_sample_data()
        
        # Conversation history for context
        self.conversation_history = []
        self.max_history_length = 10  # Keep last 10 exchanges
    
    def add_to_history(self, user_message: str, ai_response: str, sql_query: str = None):
        """Add conversation exchange to history"""
        exchange = {
            "timestamp": datetime.now().isoformat(),
            "user_message": user_message,
            "ai_response": ai_response,
            "sql_query": sql_query
        }
        self.conversation_history.append(exchange)
        
        # Keep only the last max_history_length exchanges
        if len(self.conversation_history) > self.max_history_length:
            self.conversation_history = self.conversation_history[-self.max_history_length:]
    
    def get_conversation_context(self) -> str:
        """Get formatted conversation history for context"""
        if not self.conversation_history:
            return "No previous conversation history."
        
        context_parts = ["Previous conversation context:"]
        for i, exchange in enumerate(self.conversation_history[-5:], 1):  # Last 5 exchanges
            context_parts.append(f"\n{i}. User: {exchange['user_message']}")
            if exchange['sql_query']:
                context_parts.append(f"   SQL: {exchange['sql_query']}")
            context_parts.append(f"   Result: {exchange['ai_response'][:100]}...")
        
        return "\n".join(context_parts)
    
    def clear_history(self):
        """Clear conversation history"""
        self.conversation_history = []
        print("🗑️  Conversation history cleared")
    
    def _init_gemini(self, api_key=None):
        """Initialize Gemini AI client"""
        if not GEMINI_AVAILABLE:
            print("❌ Gemini not available. Install: pip install google-generativeai")
            return
        
        # Get API key from parameter, environment variable, or prompt user
        if api_key:
            self.api_key = api_key
        elif os.getenv("GEMINI_API_KEY"):
            self.api_key = os.getenv("GEMINI_API_KEY")
        else:
            self.api_key = None
            print("⚠️  No Gemini API key provided!")
            print("   Set GEMINI_API_KEY environment variable or pass api_key parameter")
            return
        
        try:
            genai.configure(api_key=self.api_key)
            self.client = genai.GenerativeModel("gemini-2.0-flash")
            print(f"✅ Gemini AI initialized successfully")
        except Exception as e:
            print(f"❌ Gemini initialization failed: {e}")
            self.client = None
    
    def _init_openai(self, api_key=None):
        """Initialize OpenAI client"""
        if not OPENAI_AVAILABLE:
            print("❌ OpenAI not available. Install: pip install openai")
            return
        
        # Get API key from parameter, environment variable, or prompt user
        if api_key:
            self.api_key = api_key
        elif os.getenv("OPENAI_API_KEY"):
            self.api_key = os.getenv("OPENAI_API_KEY")
        else:
            self.api_key = None
            print("⚠️  No OpenAI API key provided!")
            print("   Set OPENAI_API_KEY environment variable or pass api_key parameter")
            return
        
        try:
            self.client = OpenAI(api_key=self.api_key)
            print(f"✅ OpenAI AI initialized successfully")
        except Exception as e:
            print(f"❌ OpenAI initialization failed: {e}")
            self.client = None

    def get_db_connection(self):
        """Open SQLite connection."""
        return sqlite3.connect(self.db_path)

    def _get_database_schema(self) -> Dict[str, Any]:
        """Get comprehensive database schema information."""
        schema = {
            "tables": {},
            "relationships": [],
            "indexes": [],
            "constraints": []
        }
        
        try:
            with self.get_db_connection() as conn:
                cursor = conn.cursor()
                
                # Get all tables
                cursor.execute("SELECT name FROM sqlite_master WHERE type='table'")
                tables = cursor.fetchall()
                
                for (table_name,) in tables:
                    # Get column information
                    cursor.execute(f"PRAGMA table_info({table_name})")
                    columns = cursor.fetchall()
                    
                    table_info = {
                        "columns": [],
                        "primary_keys": [],
                        "foreign_keys": []
                    }
                    
                    for col in columns:
                        col_id, col_name, col_type, not_null, default_val, pk = col
                        column_info = {
                            "name": col_name,
                            "type": col_type,
                            "not_null": bool(not_null),
                            "default": default_val,
                            "primary_key": bool(pk)
                        }
                        table_info["columns"].append(column_info)
                        
                        if pk:
                            table_info["primary_keys"].append(col_name)
                    
                    # Get foreign key information
                    cursor.execute(f"PRAGMA foreign_key_list({table_name})")
                    fks = cursor.fetchall()
                    for fk in fks:
                        table_info["foreign_keys"].append({
                            "column": fk[3],
                            "references_table": fk[2],
                            "references_column": fk[4]
                        })
                    
                    schema["tables"][table_name] = table_info
                
                # Get indexes
                cursor.execute("SELECT name, tbl_name, sql FROM sqlite_master WHERE type='index'")
                indexes = cursor.fetchall()
                for idx_name, tbl_name, idx_sql in indexes:
                    if not idx_name.startswith('sqlite_'):  # Skip system indexes
                        schema["indexes"].append({
                            "name": idx_name,
                            "table": tbl_name,
                            "sql": idx_sql
                        })
                        
        except Exception as e:
            logger.error(f"Schema error: {e}")
            
        return schema

    def _get_sample_data(self) -> Dict[str, List[Dict]]:
        """Get sample data from each table to help AI understand data patterns."""
        sample_data = {}
        
        try:
            with self.get_db_connection() as conn:
                cursor = conn.cursor()
                
                for table_name in self.db_schema["tables"].keys():
                    cursor.execute(f"SELECT * FROM {table_name} LIMIT 3")
                    rows = cursor.fetchall()
                    columns = [col[0] for col in cursor.description]
                    
                    sample_data[table_name] = [
                        dict(zip(columns, row)) for row in rows
                    ]
                    
        except Exception as e:
            logger.error(f"Sample data error: {e}")
            
        return sample_data

    def _get_table_statistics(self) -> Dict[str, Dict]:
        """Get statistics about each table."""
        stats = {}
        
        try:
            with self.get_db_connection() as conn:
                cursor = conn.cursor()
                
                for table_name in self.db_schema["tables"].keys():
                    cursor.execute(f"SELECT COUNT(*) FROM {table_name}")
                    count = cursor.fetchone()[0]
                    
                    # Get column value distributions for key columns
                    column_stats = {}
                    for col_info in self.db_schema["tables"][table_name]["columns"]:
                        col_name = col_info["name"]
                        if col_info["type"].upper() in ["TEXT", "VARCHAR"]:
                            cursor.execute(f"""
                                SELECT {col_name}, COUNT(*) as count 
                                FROM {table_name} 
                                WHERE {col_name} IS NOT NULL 
                                GROUP BY {col_name} 
                                ORDER BY count DESC 
                                LIMIT 5
                            """)
                            distributions = cursor.fetchall()
                            column_stats[col_name] = [
                                {"value": val, "count": cnt} 
                                for val, cnt in distributions
                            ]
                    
                    stats[table_name] = {
                        "row_count": count,
                        "column_distributions": column_stats
                    }
                    
        except Exception as e:
            logger.error(f"Statistics error: {e}")
            
        return stats

    def _is_safe_sql(self, sql: str) -> Tuple[bool, str]:
        """Enhanced safety check for SQL queries."""
        sql_lower = sql.lower().strip()
        
        # Check for forbidden operations (more precise matching)
        forbidden_ops = ["insert", "update", "delete", "drop", "alter", "create", "truncate", "replace"]
        for op in forbidden_ops:
            # Use word boundaries to avoid false positives like "updated_at"
            pattern = r'\b' + op + r'\b'
            if re.search(pattern, sql_lower):
                return False, f"Forbidden operation: {op}"
        
        # Must start with SELECT
        if not sql_lower.startswith("select"):
            return False, "Only SELECT queries are allowed"
        
        # Check for dangerous functions
        dangerous_functions = ["load_extension", "pragma", "attach", "detach"]
        for func in dangerous_functions:
            if func in sql_lower:
                return False, f"Dangerous function: {func}"
        
        # Validate table names
        known_tables = set(self.db_schema["tables"].keys())
        
        # Extract table names from FROM and JOIN clauses
        table_patterns = [
            r"\bfrom\s+(\w+)",
            r"\bjoin\s+(\w+)",
            r"\binto\s+(\w+)"
        ]
        
        for pattern in table_patterns:
            matches = re.findall(pattern, sql_lower)
            for match in matches:
                if match not in known_tables:
                    return False, f"Unknown table: {match}"
        
        # Check for subqueries and validate their tables too
        subquery_pattern = r"\([^)]*select[^)]*\)"
        subqueries = re.findall(subquery_pattern, sql_lower, re.IGNORECASE)
        for subquery in subqueries:
            for pattern in table_patterns:
                matches = re.findall(pattern, subquery.lower())
                for match in matches:
                    if match not in known_tables:
                        return False, f"Unknown table in subquery: {match}"
        
        # Check column names in SELECT clause (improved to handle aliases and functions)
        select_pattern = r"select\s+(.*?)\s+from"
        select_match = re.search(select_pattern, sql_lower, re.DOTALL)
        if select_match:
            select_clause = select_match.group(1)
            # Allow * and basic column references
            if "*" not in select_clause:
                # Split by comma to handle multiple columns
                columns = [col.strip() for col in select_clause.split(',')]
                
                for column in columns:
                    # Skip if it's a function call (contains parentheses)
                    if '(' in column and ')' in column:
                        # Extract the column name from function calls like COUNT(id)
                        func_match = re.search(r'\(([^)]+)\)', column)
                        if func_match:
                            col_name = func_match.group(1).strip()
                            # Check if the column inside the function exists
                            if col_name and col_name not in ['*']:
                                is_valid_column = False
                                for table_name, table_info in self.db_schema["tables"].items():
                                    if any(col["name"].lower() == col_name.lower() for col in table_info["columns"]):
                                        is_valid_column = True
                                        break
                                if not is_valid_column:
                                    return False, f"Unknown column in function: {col_name}"
                        continue
                    
                    # Handle column aliases (AS keyword)
                    if ' as ' in column:
                        # Split by AS and take the first part (actual column)
                        actual_column = column.split(' as ')[0].strip()
                        column = actual_column
                    
                    # Extract column name (remove table prefixes like table.column)
                    if '.' in column:
                        column = column.split('.')[-1].strip()
                    
                    # Skip SQL keywords
                    sql_keywords = ["select", "distinct", "count", "sum", "avg", "min", "max", "group", "order", "by", "as", "case", "when", "then", "else", "end"]
                    if column.lower() in sql_keywords:
                        continue
                    
                    # Check if it's a valid column
                    is_valid_column = False
                    for table_name, table_info in self.db_schema["tables"].items():
                        if any(col["name"].lower() == column.lower() for col in table_info["columns"]):
                            is_valid_column = True
                            break
                    
                    if not is_valid_column and column.strip():
                        return False, f"Unknown column reference: {column}"
        
        return True, "Query is safe"

    def execute_ai_sql(self, sql: str) -> str:
        """Execute AI-generated SQL query with enhanced safety checks."""
        is_safe, safety_message = self._is_safe_sql(sql)
        
        if not is_safe:
            return json.dumps({
                "error": "Unsafe SQL query",
                "reason": safety_message,
                "suggestion": "Please rephrase your request to use only SELECT queries on existing tables."
            }, indent=2)

        try:
            with self.get_db_connection() as conn:
                cursor = conn.cursor()
                cursor.execute(sql)
                rows = cursor.fetchall()
                columns = [col[0] for col in cursor.description]
                result = [dict(zip(columns, row)) for row in rows]
                
                return json.dumps({
                    "query": sql,
                    "result_count": len(result),
                    "data": result
                }, indent=2)
                
        except Exception as e:
            logger.error(f"SQL execution error: {e}")
            return json.dumps({
                "error": "SQL execution failed",
                "details": str(e),
                "query": sql
            }, indent=2)

    def chat_with_ai(self, user_message: str) -> str:
        """Enhanced AI chat that understands database schema and can generate complex queries."""
        
        if not self.client:
            provider_name = "Gemini" if self.provider == "gemini" else "OpenAI"
            return json.dumps({
                "error": f"{provider_name} API key not configured",
                "suggestion": f"Set {provider_name.upper()}_API_KEY environment variable or pass api_key parameter",
                "provider": self.provider
            }, indent=2)
        
        # Get current statistics
        table_stats = self._get_table_statistics()
        
        # Get conversation context
        conversation_context = self.get_conversation_context()
        
        # Create comprehensive system prompt with conversation history
        system_prompt = f"""
You are an advanced SQL expert for a blog database. You have deep understanding of the database schema and can generate sophisticated queries.

DATABASE SCHEMA:
{json.dumps(self.db_schema, indent=2)}

SAMPLE DATA (to understand data patterns):
{json.dumps(self.sample_data, indent=2)}

TABLE STATISTICS:
{json.dumps(table_stats, indent=2)}

CONVERSATION HISTORY:
{conversation_context}

CAPABILITIES:
- Generate complex SELECT queries with JOINs, subqueries, aggregations
- Use advanced SQL features like CASE statements, window functions, CTEs
- Create analytical queries for insights and reporting
- Handle multiple table relationships intelligently
- Optimize queries based on available data patterns
- Use conversation history to provide better context-aware responses
- Build upon previous queries and results

SAFETY RULES:
- ONLY generate SELECT queries (no INSERT, UPDATE, DELETE, DROP, ALTER)
- Use only existing tables and columns from the schema
- No dangerous functions (load_extension, pragma, etc.)
- Always validate table and column names against the schema

QUERY GUIDELINES:
- Use appropriate LIMIT clauses (default 20, max 100)
- Include meaningful column aliases for complex queries
- Use proper JOIN syntax for related tables
- Add comments for complex logic when helpful
- Consider performance implications of large result sets
- Reference previous queries when relevant (e.g., "similar to the previous query")
- Build upon previous results when user asks follow-up questions

RESPONSE FORMAT:
- Output ONLY the SQL query, nothing else
- Ensure the query is syntactically correct
- Make queries readable with proper formatting
- Use semicolon to terminate the query

IMPORTANT: Generate queries dynamically based on the actual schema and data patterns shown above. Use conversation history to understand context and provide better responses. Do not use pre-written queries. Analyze the schema, understand the relationships, and create appropriate queries for the user's specific request.

Generate a SQL query that answers the user's request:
"""

        try:
            if self.provider == "gemini":
                return self._chat_with_gemini(system_prompt, user_message)
            elif self.provider == "openai":
                return self._chat_with_openai(system_prompt, user_message)
            else:
                return json.dumps({"error": "Unknown AI provider"}, indent=2)
                
        except Exception as e:
            logger.error(f"AI chat error: {e}")
            return json.dumps({
                "error": "AI query generation failed",
                "details": str(e)
            }, indent=2)
    
    def _chat_with_gemini(self, system_prompt: str, user_message: str) -> str:
        """Chat with Gemini AI"""
        try:
            response = self.client.generate_content(
                f"{system_prompt}\n\nUser: {user_message}",
                generation_config=genai.types.GenerationConfig(
                    temperature=0.1,
                    max_output_tokens=1000,
                )
            )
            
            sql_query = response.text.strip()
            
            # Clean up the SQL query (remove any markdown formatting)
            sql_query = re.sub(r'^```sql\s*', '', sql_query)
            sql_query = re.sub(r'\s*```$', '', sql_query)
            sql_query = sql_query.strip()
            
            logger.info(f"Gemini Generated SQL: {sql_query}")
            
            # Execute the query and return results
            result = self.execute_ai_sql(sql_query)
            
            # Add to conversation history
            self.add_to_history(user_message, result, sql_query)
            
            return result
            
        except Exception as e:
            logger.error(f"Gemini chat error: {e}")
            error_result = json.dumps({
                "error": "Gemini query generation failed",
                "details": str(e)
            }, indent=2)
            
            # Add error to history too
            self.add_to_history(user_message, error_result, None)
            
            return error_result
    
    def _chat_with_openai(self, system_prompt: str, user_message: str) -> str:
        """Chat with OpenAI"""
        try:
            response = self.client.chat.completions.create(
                model="gpt-4o-mini",
                messages=[
                    {"role": "system", "content": system_prompt},
                    {"role": "user", "content": user_message},
                ],
                temperature=0.1,
                max_tokens=1000
            )

            sql_query = response.choices[0].message.content.strip()
            
            # Clean up the SQL query (remove any markdown formatting)
            sql_query = re.sub(r'^```sql\s*', '', sql_query)
            sql_query = re.sub(r'\s*```$', '', sql_query)
            sql_query = sql_query.strip()
            
            logger.info(f"OpenAI Generated SQL: {sql_query}")
            
            # Execute the query and return results
            result = self.execute_ai_sql(sql_query)
            
            # Add to conversation history
            self.add_to_history(user_message, result, sql_query)
            
            return result
            
        except Exception as e:
            logger.error(f"OpenAI chat error: {e}")
            error_result = json.dumps({
                "error": "OpenAI query generation failed",
                "details": str(e)
            }, indent=2)
            
            # Add error to history too
            self.add_to_history(user_message, error_result, None)
            
            return error_result


    def get_schema_summary(self) -> str:
        """Get a human-readable summary of the database schema."""
        summary = ["Database Schema Summary:", "=" * 50]
        
        for table_name, table_info in self.db_schema["tables"].items():
            summary.append(f"\nTable: {table_name}")
            summary.append(f"  Columns: {len(table_info['columns'])}")
            
            for col in table_info["columns"]:
                pk_marker = " (PRIMARY KEY)" if col["primary_key"] else ""
                nn_marker = " (NOT NULL)" if col["not_null"] else ""
                summary.append(f"    - {col['name']} ({col['type']}){pk_marker}{nn_marker}")
            
            if table_info["foreign_keys"]:
                summary.append("  Foreign Keys:")
                for fk in table_info["foreign_keys"]:
                    summary.append(f"    - {fk['column']} -> {fk['references_table']}.{fk['references_column']}")
        
        return "\n".join(summary)

    def suggest_queries(self) -> List[str]:
        """Generate AI-powered query suggestions based on actual database schema and data patterns."""
        if not self.client:
            provider_name = "Gemini" if self.provider == "gemini" else "OpenAI"
            return [f"AI suggestions require {provider_name} API key"]
        
        try:
            # Use AI to generate suggestions based on actual schema
            system_prompt = f"""
You are a SQL expert analyzing this database schema. Generate 10 interesting and useful query suggestions based on the actual tables, columns, and relationships.

DATABASE SCHEMA:
{json.dumps(self.db_schema, indent=2)}

SAMPLE DATA:
{json.dumps(self.sample_data, indent=2)}

Generate 10 specific, actionable query suggestions that would be valuable for this database. Focus on:
- Relationships between tables
- Data patterns you can see
- Useful analytics and insights
- Practical business questions

Return only the query suggestions, one per line, without numbering or explanations.
"""

            if self.provider == "gemini":
                response = self.client.generate_content(
                    f"{system_prompt}\n\nUser: Generate 10 query suggestions based on this database schema and sample data.",
                    generation_config=genai.types.GenerationConfig(
                        temperature=0.3,
                        max_output_tokens=500,
                    )
                )
                suggestions_text = response.text.strip()
            else:  # openai
                response = self.client.chat.completions.create(
                    model="gpt-4o-mini",
                    messages=[
                        {"role": "system", "content": system_prompt},
                        {"role": "user", "content": "Generate 10 query suggestions based on this database schema and sample data."},
                    ],
                    temperature=0.3,
                    max_tokens=500
                )
                suggestions_text = response.choices[0].message.content.strip()

            suggestions = [s.strip() for s in suggestions_text.split('\n') if s.strip()]
            
            # Clean up any numbering or formatting
            cleaned_suggestions = []
            for suggestion in suggestions:
                # Remove numbering like "1. ", "2. ", etc.
                suggestion = re.sub(r'^\d+\.\s*', '', suggestion)
                # Remove bullet points
                suggestion = re.sub(r'^[-*]\s*', '', suggestion)
                if suggestion:
                    cleaned_suggestions.append(suggestion)
            
            return cleaned_suggestions[:10]  # Limit to 10 suggestions
            
        except Exception as e:
            logger.error(f"AI suggestion generation error: {e}")
            return ["AI-generated suggestions unavailable"]

    def validate_query_syntax(self, sql: str) -> Tuple[bool, str]:
        """Validate SQL syntax without executing it."""
        try:
            with self.get_db_connection() as conn:
                cursor = conn.cursor()
                cursor.execute(f"EXPLAIN QUERY PLAN {sql}")
                return True, "Query syntax is valid"
        except Exception as e:
            return False, f"Syntax error: {str(e)}"


# --- Example usage ---
if __name__ == "__main__":
    load_dotenv()
    GEMINI_API_KEY = os.getenv("GEMINI_API_KEY")
    # Initialize the AI (defaults to Gemini, can specify provider)
    ai = BlogAISQL(db_path="blog.db", provider="gemini", api_key=GEMINI_API_KEY)
    
    print("🤖 Enhanced Blog AI SQL Assistant")
    print("=" * 50)
    print(f"Provider: {ai.provider.upper()}")
    print("\nDatabase Schema:")
    print(ai.get_schema_summary())
    
    print("\n📊 AI-Generated Query Suggestions:")
    suggestions = ai.suggest_queries()
    for i, suggestion in enumerate(suggestions, 1):
        print(f"{i:2d}. {suggestion}")
    
    print("\n" + "=" * 50)
    print("Interactive Mode - Type your questions or 'quit' to exit")
    print("Commands: 'schema', 'suggestions', 'history', 'clear'")
    print("=" * 50)
    
    while True:
        try:
            user_input = input("\n💬 Your question: ").strip()
            
            if user_input.lower() in ['quit', 'exit', 'bye', 'q']:
                print("👋 Goodbye!")
                break
            
            if not user_input:
                continue
            
            if user_input.lower() == 'schema':
                print(ai.get_schema_summary())
                continue
            
            if user_input.lower() == 'suggestions':
                print("\n📊 AI-Generated Query Suggestions:")
                suggestions = ai.suggest_queries()
                for i, suggestion in enumerate(suggestions, 1):
                    print(f"{i:2d}. {suggestion}")
                continue
            
            if user_input.lower() == 'history':
                print("\n📜 Conversation History:")
                if ai.conversation_history:
                    for i, exchange in enumerate(ai.conversation_history, 1):
                        print(f"\n{i}. User: {exchange['user_message']}")
                        if exchange['sql_query']:
                            print(f"   SQL: {exchange['sql_query']}")
                        print(f"   Time: {exchange['timestamp']}")
                else:
                    print("   No conversation history yet.")
                continue
            
            if user_input.lower() == 'clear':
                ai.clear_history()
                continue
            
            print("\n🤖 AI is analyzing your request...")
            result = ai.chat_with_ai(user_input)
            print(f"\n📋 Result:\n{result}")
            
        except KeyboardInterrupt:
            print("\n\n👋 Goodbye!")
            break
        except Exception as e:
            print(f"\n❌ Error: {e}")
            logger.error(f"Main loop error: {e}")
